package router

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"keel-api/app/upload"
	"keel-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// Limit the whole multipart request, including fields and boundaries.
const maxUploadBytes int64 = 32 << 20

func Upload(rg *gin.RouterGroup) {
	h := &upload.Handler{}
	rg.POST("/v1/upload", limitUpload, h.Upload)
}

func limitUpload(c *gin.Context) {
	req := c.Request
	req.Body = http.MaxBytesReader(c.Writer, req.Body, maxUploadBytes)
	if req.ContentLength > maxUploadBytes {
		uploadError(c, http.StatusRequestEntityTooLarge)
		return
	}
	if err := req.ParseMultipartForm(8 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			uploadError(c, http.StatusRequestEntityTooLarge)
			return
		}
		uploadError(c, http.StatusBadRequest)
		return
	}
	c.Next()
}

func uploadError(c *gin.Context, status int) {
	c.AbortWithStatusJSON(status, response.Resp{Code: status, Message: http.StatusText(status)})
}

var uploadName = regexp.MustCompile(`^[0-9]+(\.[^/\\:\x00-\x1f]*)?$`)

// Serve only generated upload names. Never list the directory or render active content.
func download(c *gin.Context) {
	name := c.Param("name")
	if !uploadName.MatchString(name) || !filepath.IsLocal(name) {
		response.NotFound(c)
		return
	}
	file, err := os.OpenInRoot(filepath.Join("runtime", "uploads"), name)
	if err != nil {
		response.NotFound(c)
		return
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil || !stat.Mode().IsRegular() {
		response.NotFound(c)
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Disposition", "attachment")
	c.Header("Content-Type", "application/octet-stream")
	http.ServeContent(c.Writer, c.Request, name, stat.ModTime(), file)
}
