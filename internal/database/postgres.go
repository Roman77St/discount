package database

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InitPostgresPool(ctx context.Context, dbUrl string, log *slog.Logger) (*pgxpool.Pool, error) {
	log.Info("connecting to database", "db_url", dbUrl)

	ctx, cancel := context.WithTimeout(ctx, time.Second* 5)
	defer cancel()

	dbConfig, err := pgxpool.ParseConfig(dbUrl)
	if err != nil {
		log.Error("Failed to parse PostgreSQL DSN", "error", err)
		return nil, err
	}

	dbConfig.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		log.Error("Failed to create PostgreSQL connection pool", "error", err)
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		log.Error("Failed to ping PostgreSQL database", "error", err)
		pool.Close()
		return nil, err
	}
	log.Info("database connection pool initialized successfully")

	return pool, nil
}