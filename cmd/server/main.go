package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dev/price-tracker/internal/checker"
	"github.com/dev/price-tracker/internal/config"
	"github.com/dev/price-tracker/internal/database"
	"github.com/dev/price-tracker/internal/handler"
	"github.com/dev/price-tracker/internal/repository"
	"github.com/dev/price-tracker/pkg/coingecko"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	alertRepo := repository.NewAlertRepository(db)
	h := handler.New(alertRepo)

	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	h.Register(router)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	coingeckoClient := coingecko.NewClient(cfg.CoinGeckoURL)
	priceChecker := checker.NewPriceChecker(alertRepo, coingeckoClient, cfg.WorkerCount, cfg.PriceCheckEvery)
	go priceChecker.Start(ctx)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown: %v", err)
	}
}
