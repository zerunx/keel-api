package ws

import (
	"nova-api/pkg/logger"
	"nova-api/pkg/response"
	"nova-api/pkg/validator"
	"nova-api/pkg/ws"

	"github.com/gin-gonic/gin"
)

type Handler struct {
}

func (*Handler) Ws(c *gin.Context) {
	if err := ws.Upgrade(c); err != nil {
		logger.Error("ws upgrade failed", err)
	}
}

func (*Handler) TestSendWs(c *gin.Context) {
	var params TestSendWsRequest
	if c.Request.ContentLength != 0 {
		if err := validator.Bind(c, &params); err != nil {
			response.Fail(c, err)
			return
		}
	}

	err := WsService{}.TestSendWs(c.Request.Context(), params.Message)
	if err != nil {
		logger.Error("ws test send failed", err)
		response.Fail(c, err)
		return
	}

	response.Success(c, nil)
}
