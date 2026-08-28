package upload

import (
	bizerr "nova-api/pkg/errors"
	"nova-api/pkg/logger"
	"nova-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type Handler struct{}

func (*Handler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, bizerr.New("请选择文件"))
		return
	}

	result, err := UploadService{}.Upload(c.Request.Context(), file)
	if err != nil {
		logger.Error("upload failed", err)
		response.Fail(c, err)
		return
	}

	response.Success(c, result)
}
