package httpapi

import (
	"net/http"

	"github.com/ImSoHappi/fintu-app/api/internal/portfolio"
	"github.com/ImSoHappi/fintu-app/api/internal/stock"
	"github.com/gin-gonic/gin"
)

// NewRouter builds the Gin HTTP engine with CORS, healthcheck, and resource routes.
func NewRouter(stockSvc *stock.Service, portfolioSvc *portfolio.Service, corsOrigin string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), corsMiddleware(corsOrigin))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	stockHandler := NewStockHandler(stockSvc)
	portfolioHandler := NewPortfolioHandler(portfolioSvc)

	api := r.Group("/api")
	{
		api.GET("/stocks", stockHandler.list)
		api.PATCH("/stocks/:symbol", stockHandler.updatePrice)

		api.GET("/portfolios/:id", portfolioHandler.get)
		api.PATCH("/portfolios/:id", portfolioHandler.update)
		api.PUT("/portfolios/:id/allocations", portfolioHandler.setAllocations)
		api.PUT("/portfolios/:id/smart-config", portfolioHandler.updateSmartConfig)
		api.POST("/portfolios/:id/rebalances", portfolioHandler.executeRebalance)
		api.GET("/portfolios/:id/activity-logs", portfolioHandler.listActivityLogs)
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
