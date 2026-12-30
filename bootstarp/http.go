package bootstrap

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"keel-api/configs"
	"keel-api/internal/middleware"
	"keel-api/internal/utils"
	"keel-api/pkg/response"
	"keel-api/router"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	gin.SetMode(utils.String("GIN_MODE", gin.DebugMode))

	r := gin.New()

	_ = r.SetTrustedProxies(nil)

	r.Use(
		gin.Logger(),
		middleware.Recovery(),
		middleware.CORS(),
	)

	// 开启405错误
	r.HandleMethodNotAllowed = true

	r.NoRoute(func(c *gin.Context) {
		response.NotFound(c)
	})

	r.NoMethod(func(c *gin.Context) {
		response.MethodNotAllowed(c)
	})

	router.Register(r)

	return r
}

func InitHTTP() {
	r := NewRouter()
	addr := fmt.Sprintf(
		"%s:%d",
		configs.App.Server.Host,
		configs.App.Server.Port,
	)

	server := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen %s: %v", addr, err)
	}
}
