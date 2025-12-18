package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
	httpSwagger "github.com/swaggo/http-swagger"

	"online-subscriptions-service/internal/config"
	"online-subscriptions-service/internal/subscription"
	httpserver "online-subscriptions-service/server/http"

	_ "online-subscriptions-service/docs"
)

// @title Online Subscriptions Service API
// @version 1.0
// @description REST API for managing user online subscriptions
// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load configuration
	cfg := config.Load()

	// Setup logger
	config.SetupLogger(cfg.LogFormat, cfg.LogLevel)

	log.Info().
		Str("port", cfg.Port).
		Str("log_level", cfg.LogLevel).
		Msg("starting online-subscriptions-service")

	// Connect to database
	ctx := context.Background()
	pools := config.OpenPools(ctx, cfg)
	defer pools.DB.Close()

	// Create main router
	r := chi.NewRouter()

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Swagger UI
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// Mount subscription routes under /api/v1
	subscriptionRouter := subscription.NewSubrouter(pools.DB, log.Logger)
	r.Mount("/api/v1", subscriptionRouter)

	// Create and start server
	server := httpserver.New(":"+cfg.Port, r, log.Logger)

	// Graceful shutdown
	go func() {
		if err := server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	// Wait a bit for server to start listening
	time.Sleep(100 * time.Millisecond)

	// Log service URLs
	log.Info().
		Str("api_url", "http://localhost:"+cfg.Port+"/api/v1").
		Str("swagger_url", "http://localhost:"+cfg.Port+"/swagger/index.html").
		Str("health_url", "http://localhost:"+cfg.Port+"/health").
		Msg("service started successfully")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down server...")

	// Give outstanding requests 10 seconds to complete
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("server forced to shutdown")
	}

	log.Info().Msg("server exited properly")
}
