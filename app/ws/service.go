package ws

import (
	"context"

	"nova-api/pkg/ws"
)

type WsService struct{}

func (s WsService) TestSendWs(ctx context.Context, message string) error {
	if message == "" {
		message = "hello from user service"
	}

	return ws.Manager.BroadcastSuccess(map[string]interface{}{
		"message": message,
		"online":  ws.Manager.Count(),
	})
}
