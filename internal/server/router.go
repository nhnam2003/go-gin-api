package server

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/middleware"
	"backend/internal/modules/auth"
	"backend/internal/modules/role"
	"backend/internal/modules/user"
)

func (s *Server) RegisterRoutes() {
	api := s.engine.Group("/api/v1")

	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	protected := api.Group("")
	protected.Use(middleware.RequireAuth(s.cfg))
	{
		roleRepo := role.RegisterRoutes(protected, s.cfg, s.db, s.roleCache)

		auth.RegisterRoutes(api, s.cfg, s.db, roleRepo)

		user.RegisterRoutes(protected, s.cfg, s.db, roleRepo, s.roleCache)
	}
}
