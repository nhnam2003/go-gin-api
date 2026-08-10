package user

import (
	"cloud.google.com/go/firestore"
	"github.com/gin-gonic/gin"

	"backend/internal/config"
	"backend/internal/domain"
	"backend/internal/middleware"
	"backend/pkg/cache"
)

func RegisterRoutes(
	rg *gin.RouterGroup,
	cfg *config.Config,
	db *firestore.Client,
	roleRepo middleware.RoleRepository,
	roleCache cache.RoleCache,
) {
	repo := newRepository(db)
	svc := newService(repo, roleRepo)
	h := newHandler(svc)

	rg.GET("/users/me", h.GetMe)

	rg.GET("/users/:id",
		middleware.RequirePermission(domain.ModuleUser, []domain.PrivilegeAction{domain.ActionViewDetail}, roleRepo, roleCache),
		h.GetUser)

	rg.PUT("/users/:id",
		middleware.RequirePermission(domain.ModuleUser, []domain.PrivilegeAction{domain.ActionEdit}, roleRepo, roleCache),
		h.UpdateUser)

	rg.DELETE("/users/:id",
		middleware.RequirePermission(domain.ModuleUser, []domain.PrivilegeAction{domain.ActionDelete}, roleRepo, roleCache),
		h.DeleteUser)

	rg.PATCH("/users/:id/roles",
		middleware.RequirePermission(domain.ModuleUser, []domain.PrivilegeAction{domain.ActionEdit}, roleRepo, roleCache),
		h.AssignRoles)
}
