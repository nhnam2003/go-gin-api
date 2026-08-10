package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"

	"backend/internal/config"
	"backend/internal/delivery/http"
	"backend/internal/repository"
	"backend/internal/service"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	ctx := context.Background()
	client, err := config.ConnectDB(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to Firebase: %v", err)
	}
	defer client.Close()

	// Initialize Repositories
	userRepo := repository.NewUserRepository(client)

	// Initialize Services
	authSvc := service.NewAuthService(userRepo)
	userSvc := service.NewUserService(userRepo)

	// Initialize Gin Router
	router := http.NewRouter(authSvc, userSvc)

	log.Println("Server is running on http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
