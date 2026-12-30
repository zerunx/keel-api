package middleware

import (
	"nova-api/pkg/logger"
	"nova-api/pkg/response"

	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("error in interception system",
					"error", err,
					"method", c.Request.Method,
					"route", c.FullPath(),
				)
				c.Abort()
				if !c.Writer.Written() {
					response.InternalServerError(c)
				}
			}
		}()
		c.Next()
	}
}
