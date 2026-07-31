package ws

import (
	"net/http"
	"time"

	"nova-api/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func Upgrade(c *gin.Context) error {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return err
	}

	client := &Client{
		Conn:     conn,
		ExpireAt: time.Now().Add(5 * time.Minute),
	}

	Manager.Add(client)
	_ = Manager.Success(client, map[string]interface{}{
		"connected": true,
	})

	go readLoop(client)
	go autoClose(client)

	return nil
}

func readLoop(client *Client) {
	defer func() {
		client.Conn.Close()
		Manager.Remove(client)
	}()

	for {
		_, msg, err := client.Conn.ReadMessage()
		if err != nil {
			logger.Info("ws disconnect")
			break
		}
		logger.Info("ws receive: " + string(msg))

		_ = Manager.Success(client, map[string]interface{}{
			"echo": string(msg),
		})
	}
}

func autoClose(client *Client) {
	time.Sleep(5 * time.Minute)
	logger.Info("ws timeout close")
	client.Conn.Close()
	Manager.Remove(client)
}
