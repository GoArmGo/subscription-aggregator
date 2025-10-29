package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GoArmGo/subscription-aggregator/internal/app"
	"github.com/GoArmGo/subscription-aggregator/internal/infrastructure/config"
	"github.com/GoArmGo/subscription-aggregator/internal/infrastructure/http/router"
	"github.com/GoArmGo/subscription-aggregator/internal/infrastructure/logger"
	"github.com/GoArmGo/subscription-aggregator/internal/infrastructure/storage/postgres"

	_ "github.com/lib/pq"
)

// REST-сервис для агрегации данных об онлайн-подписках
func main() {

	cfg, err := config.LoadConfig("./config")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fatal: failed to load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.SetupLogger(cfg.Log.Level)
	log.Info("Service starting", "config_port", cfg.Server.Port, "log_level", cfg.Log.Level)

	db, err := postgres.ConnectDB(cfg.Database)
	if err != nil {
		log.Error("Fatal: failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Error("Error closing DB connection", "error", err)
		}
	}()
	log.Info("Successfully connected to PostgreSQL")

	repo := postgres.NewSubscriptionRepository(db)
	service := app.NewSubscriptionService(repo)

	httpRouter := router.NewRouter(service)
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)

	srv := &http.Server{
		Addr:    serverAddr,
		Handler: httpRouter,
	}

	go func() {
		log.Info("HTTP server listening", "address", serverAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("HTTP server failed to listen or serve", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutdown signal received. Shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	log.Info("Server exited gracefully.")
}
