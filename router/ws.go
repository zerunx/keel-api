package router

import (
	"net"
	"os"

	"nova-api/app/ws"
	"nova-api/pkg/response"

	"github.com/gin-gonic/gin"
)

func Ws(r *gin.Engine) {
	h := &ws.Handler{}
	r.GET("/ws", h.Ws)
	if gin.Mode() == gin.DebugMode && os.Getenv("APP_ENV") == "local" && os.Getenv("ENABLE_WS_TEST") == "true" {
		r.POST("/ws/test", func(c *gin.Context) {
			ip := net.ParseIP(c.RemoteIP())
			if !ip.IsLoopback() || c.GetHeader("Origin") != "" || c.GetHeader("X-Forwarded-For") != "" {
				c.Abort()
				response.Forbidden(c)
				return
			}
			h.TestSendWs(c)
		})
	}
}
