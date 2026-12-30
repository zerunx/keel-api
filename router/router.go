package router

import "github.com/gin-gonic/gin"

func Register(r *gin.Engine) {
	api := r.Group("/api")
	User(api)
	Upload(api)
	r.GET("/uploads/:name", download)
	r.HEAD("/uploads/:name", download)

	Ws(r)
}
