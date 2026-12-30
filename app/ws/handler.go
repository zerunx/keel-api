package ws

import (
	"keel-api/pkg/logger"
	"keel-api/pkg/ws"

	"github.com/gin-gonic/gin"
)

type Handler struct {
}

func (*Handler) Ws(c *gin.Context) {
	if err := ws.Upgrade(c); err != nil {
		logger.Error("ws upgrade failed", err)
	}
}
