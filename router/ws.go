package router

import (
	"keel-api/app/ws"

	"github.com/gin-gonic/gin"
)

func Ws(r *gin.Engine) {
	h := &ws.Handler{}
	r.GET("/ws", h.Ws)
}
