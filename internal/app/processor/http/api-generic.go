package rprocessor

import (
	"net/http"

	"github.com/gin-gonic/gin"

	rhandler "github.com/anatolijostaninmailru-dot/order-service/internal/app/handler/http"
)

func vGenericRegisterHealthCheck(router *gin.Engine, health rhandler.Health) {
	router.GET("/health", health.LastCheck)
}

func handleNotFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
}
