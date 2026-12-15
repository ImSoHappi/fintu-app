package server

import (
	"net/http"

	"github.com/ImSoHappi/fintu-app/api/internal/portfolio"
	"github.com/ImSoHappi/fintu-app/api/internal/stock"
	"github.com/gin-gonic/gin"
)

// NewRouter builds the Gin HTTP engine with CORS, healthcheck, and feature routes.
func NewRouter(stockHandler *stock.Handler, portfolioHandler *portfolio.Handler, corsOrigin string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), corsMiddleware(corsOrigin))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	stockHandler.RegisterRoutes(api)
	portfolioHandler.RegisterRoutes(api)

	return r
}

func corsMiddleware(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", allowedOrigin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
