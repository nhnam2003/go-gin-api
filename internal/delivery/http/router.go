package http

import (
	"github.com/gin-gonic/gin"

	"backend/internal/delivery/http/handlers"
	"backend/internal/middleware"
	"backend/internal/service"
)

func NewRouter(authSvc service.AuthService, userSvc service.UserService) *gin.Engine {
	router := gin.Default()

	router.Use(middleware.AuthMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	router.POST("/register", handlers.RegisterHandler(authSvc))
	router.POST("/login", handlers.LoginHandler(authSvc))
	router.GET("/users/:id", handlers.GetUserHandler(userSvc))
	router.PUT("/users/:id", handlers.UpdateUserHandler(userSvc))
	router.DELETE("/users/:id", handlers.DeleteUserHandler(userSvc))
	router.GET("/me", handlers.MeHandler(userSvc))

	return router
}
