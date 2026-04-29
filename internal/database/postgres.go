package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Roman77St/discount/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)



func InitPostgresPool(ctx context.Context, cfg *config.Config, logger *slog.Logger) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second* 5)
	defer cancel()

	dsn := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	dbConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		logger.Error("Failed to parse PostgreSQL DSN", "error", err)
		return nil, err
	}

	dbConfig.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		logger.Error("Failed to create PostgreSQL connection pool", "error", err)
		return nil, err
	}
	return pool, nil
}