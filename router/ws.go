package router

import (
	"nova-api/app/ws"

	"github.com/gin-gonic/gin"
)

func Ws(r *gin.Engine) {
	h := &ws.Handler{}
	r.GET("/ws", h.Ws)
	r.POST("/ws/test", h.TestSendWs)
}
