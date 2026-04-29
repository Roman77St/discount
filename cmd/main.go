package main

import (
	"fmt"
	"os"

	"github.com/Roman77St/discount/internal/config"
	"github.com/Roman77St/discount/internal/logger"
)


func main() {

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}
	// 2. Init logger
	logger := logger.New(cfg.Env)

	logger.Info("Logger initialized", "env", cfg.Env)
	logger.Info("Config loaded successfully", "app_host", cfg.AppHost, "app_port", cfg.AppPort)


	// 3. Init database (pgxpool)

	// 4. Init repositories

	// 5. Init services

	// 6. Init handlers

	// 7. Setup router (net/http)

	// 8. Create HTTP server

	// 9. Start server (goroutine)

	// 10. Graceful shutdown (signals)

}