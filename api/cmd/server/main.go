// Package main starts the Fintu HTTP server.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/ImSoHappi/fintu-app/api/internal/config"
	httpapi "github.com/ImSoHappi/fintu-app/api/internal/http"
	"github.com/ImSoHappi/fintu-app/api/internal/portfolio"
	"github.com/ImSoHappi/fintu-app/api/internal/repository/postgres"
	"github.com/ImSoHappi/fintu-app/api/internal/stock"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := config.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer pool.Close()

	stockRepo := postgres.NewStockRepo(pool)
	portfolioRepo := postgres.NewPortfolioRepo(pool)

	stockSvc := stock.NewService(stockRepo)
	portfolioSvc := portfolio.NewService(portfolioRepo, stockRepo)

	router := httpapi.NewRouter(stockSvc, portfolioSvc, cfg.CORSOrigin)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("fintu-api listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
