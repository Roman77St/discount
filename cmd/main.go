package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Roman77St/discount/internal/config"
	"github.com/Roman77St/discount/internal/database"
	"github.com/Roman77St/discount/internal/handler"
	"github.com/Roman77St/discount/internal/http/middleware"
	"github.com/Roman77St/discount/internal/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)


func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}
	// 2. Init logger
	log := logger.New(cfg.Env)

	log.Info("logger initialized", "env", cfg.Env)
	log.Info("config loaded successfully", "app_host", cfg.AppHost, "app_port", cfg.AppPort)

	// 3. Init database connection pool
	dbUrl := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	dbPool, err := database.InitPostgresPool(ctx, dbUrl, log)
	if err != nil {
		log.Error("failed to initialize PostgreSQL connection pool", "error", err)
		os.Exit(1)
	}


	// 4. Init repositories

	// 5. Init services

	// 6. Init handlers


	// 7. Setup router (net/http)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.HealthHandler)

	handler := middleware.Chain(mux, middleware.Logging(log))

	// 8. Create HTTP server
	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", cfg.AppHost, cfg.AppPort),
		Handler: handler,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 120 * time.Second,
	}

	// 9. Start server (goroutine)
	errCh := make(chan error, 1)

	go func ()  {
		log.Info("starting server", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("server error: %v", err)
		}
	}()

	// 10. Graceful shutdown (signals)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(quit)

	select {
	case err := <-errCh:
		log.Error("server error", "error", err)
	case sig := <-quit:
		log.Info("received shutdown signal", "signal", sig)
	}

	log.Info("application shutting down...")
	gracefulShutdown(server, log, dbPool)
	log.Info("application shutdown complete")
}

func gracefulShutdown(server *http.Server, log *slog.Logger, db *pgxpool.Pool) {
	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", "error", err)
	} else {
		log.Info("server exited gracefully")
	}
	db.Close()
	log.Info("database connection pool closed")
}