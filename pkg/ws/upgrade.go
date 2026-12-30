package ws

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	idleTimeout     = 5 * time.Minute
	maxMessageBytes = 1 << 20
)

// Keep Gorilla's default same-host check for browser origins.
var upgrader = websocket.Upgrader{HandshakeTimeout: writeTimeout}

func Upgrade(c *gin.Context) error {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return err
	}
	client := &Client{Conn: conn}
	if err := Manager.Success(client, map[string]bool{"connected": true}); err != nil {
		return err
	}
	Manager.Add(client)
	go readLoop(client)
	return nil
}

func (c *Client) refreshDeadline() error {
	deadline := time.Now().Add(idleTimeout)
	if !c.ExpireAt.IsZero() && c.ExpireAt.Before(deadline) {
		deadline = c.ExpireAt
	}
	return c.Conn.SetReadDeadline(deadline)
}

func readLoop(client *Client) {
	defer Manager.Remove(client)
	defer client.Conn.Close()
	conn := client.Conn
	conn.SetReadLimit(maxMessageBytes)
	if err := client.refreshDeadline(); err != nil {
		return
	}
	conn.SetPongHandler(func(string) error { return client.refreshDeadline() })
	ping := conn.PingHandler()
	conn.SetPingHandler(func(s string) error {
		if err := client.refreshDeadline(); err != nil {
			return err
		}
		return ping(s)
	})
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if err = client.refreshDeadline(); err != nil {
			return
		}
		if err = Manager.Success(client, map[string]string{"echo": string(msg)}); err != nil {
			return
		}
	}
}
