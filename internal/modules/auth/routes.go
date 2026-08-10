package auth

import (
	"cloud.google.com/go/firestore"
	"github.com/gin-gonic/gin"

	"backend/internal/config"
	"backend/internal/middleware"
)

func RegisterRoutes(rg *gin.RouterGroup, cfg *config.Config, db *firestore.Client, roleRepo middleware.RoleRepository) {
	repo := newRepository(db)
	svc := newService(repo, cfg)
	h := newHandler(svc, roleRepo)

	auth := rg.Group("/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
	}
}
