package http

import (
	"github.com/gin-gonic/gin"
	"go-gin-api/internal/delivery/graphql/middleware"
)

func NewRouter() *gin.Engine {
	router := gin.Default()

	// Apply global middleware
	router.Use(middleware.AuthMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})


	// Note: GraphQL handler will be registered in main.go
	return router
}
