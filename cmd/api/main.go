package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"

	"backend/internal/config"
	"backend/internal/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	ctx := context.Background()
	db, err := config.ConnectDB(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Firebase: %v", err)
	}
	defer db.Close()

	srv := server.New(cfg, db)
	srv.RegisterRoutes()

	log.Printf("Server running on http://localhost:%s (env: %s)", cfg.Port, cfg.Env)
	if err := srv.Run(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
