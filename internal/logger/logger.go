package logger

import (
	"log/slog"
	"os"
)



func New(env string) *slog.Logger {
	var handler slog.Handler

	opts := &slog.HandlerOptions{}

	switch env {
	case "local":
		opts.Level = slog.LevelDebug
		handler = slog.NewTextHandler(os.Stdout, opts)
	case "prod":
		opts.Level = slog.LevelInfo
		handler = slog.NewJSONHandler(os.Stdout, opts)
	default:
		opts.Level = slog.LevelInfo
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}