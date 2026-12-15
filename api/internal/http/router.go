package httpapi

import (
	"net/http"

	"github.com/ImSoHappi/fintu-app/api/internal/service"
	"github.com/gin-gonic/gin"
)

// NewRouter builds the Gin HTTP engine with CORS, healthcheck, and resource routes.
func NewRouter(stockSvc *service.StockService, portfolioSvc *service.PortfolioService, corsOrigin string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), corsMiddleware(corsOrigin))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	stockHandler := NewStockHandler(stockSvc)
	portfolioHandler := NewPortfolioHandler(portfolioSvc)

	api := r.Group("/api")
	{
		api.GET("/stocks", stockHandler.List)
		api.PATCH("/stocks/:symbol", stockHandler.UpdatePrice)

		api.GET("/portfolios/:id", portfolioHandler.Get)
		api.PATCH("/portfolios/:id", portfolioHandler.Update)
		api.PUT("/portfolios/:id/allocations", portfolioHandler.SetAllocations)
		api.PUT("/portfolios/:id/smart-config", portfolioHandler.UpdateSmartConfig)
		api.POST("/portfolios/:id/rebalances", portfolioHandler.ExecuteRebalance)
		api.GET("/portfolios/:id/activity-logs", portfolioHandler.ListActivityLogs)
	}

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
