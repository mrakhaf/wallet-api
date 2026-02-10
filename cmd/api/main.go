package main

import (
	"wallet-api/internal/config"
	"wallet-api/internal/http"
	"wallet-api/internal/infrastructure/database"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db := database.NewMySQLConnection(cfg.Database)
	defer db.Close()

	// Initialize and start HTTP server
	server := http.NewServer(cfg, db)
	server.Start()
}
