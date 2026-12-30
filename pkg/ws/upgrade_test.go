package ws

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func TestConnectionLifecycle(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/ws", func(c *gin.Context) {
		if err := Upgrade(c); err != nil {
			t.Error(err)
		}
	})
	srv := httptest.NewServer(r)
	defer srv.Close()
	dialer := websocket.Dialer{HandshakeTimeout: 3 * time.Second}
	conn, _, err := dialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = conn.SetReadDeadline(time.Now().Add(4 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var msg struct {
		Data struct {
			Connected bool
			Echo      string
		}
	}
	if err = conn.ReadJSON(&msg); err != nil || !msg.Data.Connected {
		t.Fatal(err, msg)
	}
	if err = conn.WriteMessage(websocket.TextMessage, []byte("test")); err != nil {
		t.Fatal(err)
	}
	if err = conn.ReadJSON(&msg); err != nil || msg.Data.Echo != "test" || Manager.Count() != 1 {
		t.Fatal(err, msg)
	}
	client := Manager.Clients()[0]
	if !client.ExpireAt.IsZero() {
		t.Fatal("unexpected fixed expiry")
	}
	// A small final fragment beyond the limit forces a close on the server.
	if err = conn.WriteMessage(websocket.TextMessage, make([]byte, maxMessageBytes+1)); err != nil {
		t.Fatal(err)
	}
	_, _, err = conn.ReadMessage()
	if !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Fatal(err)
	}
	stop := time.Now().Add(2 * time.Second)
	for Manager.Count() != 0 && time.Now().Before(stop) {
		time.Sleep(5 * time.Millisecond)
	}
	if Manager.Count() != 0 {
		t.Fatal("disconnected client retained")
	}
}

func TestReadDeadline(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/ws", func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		readLoop(&Client{Conn: conn, ExpireAt: time.Now().Add(50 * time.Millisecond)})
	})
	srv := httptest.NewServer(r)
	defer srv.Close()
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, _, err = conn.ReadMessage()
	if !websocket.IsCloseError(err, websocket.CloseAbnormalClosure) {
		t.Fatalf("expected server to close expired connection: %v", err)
	}
}
