package main

import (
	"log"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"

	"github.com/gin-gonic/gin"
	"go-gin-api/internal/config"
	"go-gin-api/internal/delivery/graphql/generated"
	"go-gin-api/internal/delivery/graphql/resolvers"
	"go-gin-api/internal/delivery/http"
	"go-gin-api/internal/repository"
	"go-gin-api/internal/service"
)

func main() {
	// Connect to Database (Replace with env vars in real app)
	db, err := config.ConnectDB("localhost", "postgres", "postgres", "goginapi", "5432")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize Repositories
	userRepo := repository.NewUserRepository(db)

	// Initialize Services
	authSvc := service.NewAuthService(userRepo)
	userSvc := service.NewUserService(userRepo)

	// Initialize Gin Router
	router := http.NewRouter()

	// Initialize GraphQL Server
	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{
		Resolvers: &resolvers.Resolver{
			AuthService: authSvc,
			UserService: userSvc,
		},
	}))

	// GraphQL Routes
	router.POST("/query", func(c *gin.Context) {
		srv.ServeHTTP(c.Writer, c.Request)
	})

	router.GET("/", func(c *gin.Context) {
		playground.Handler("GraphQL playground", "/query").ServeHTTP(c.Writer, c.Request)
	})

	log.Println("Server is running on http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
