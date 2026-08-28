package router

import (
	"nova-api/app/upload"

	"github.com/gin-gonic/gin"
)

func Upload(rg *gin.RouterGroup) {
	h := &upload.Handler{}
	r := rg.Group("/v1")
	{
		r.POST("/upload", h.Upload)
	}
}
