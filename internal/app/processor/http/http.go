package rprocessor

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/anatolijostaninmailru-dot/order-service/internal/app/config/section"
	rhandler "github.com/anatolijostaninmailru-dot/order-service/internal/app/handler/http"
)

type httpProc struct {
	server http.Server
}

func NewHTTP(health rhandler.Health, cfg section.ProcessorWebServer) *httpProc {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.NoRoute(handleNotFound)
	vGenericRegisterHealthCheck(router, health)

	for _, route := range router.Routes() {
		log.Printf("Route registered: %s %s", route.Method, route.Path)
	}

	return &httpProc{
		server: http.Server{
			Addr:              fmt.Sprintf(":%d", cfg.ListenPort),
			Handler:           router,
			ReadHeaderTimeout: 5 * time.Second,
		},
	}
}

func (p *httpProc) Serve() error {
	log.Printf("Starting HTTP server on %s", p.server.Addr)
	return p.server.ListenAndServe()
}
