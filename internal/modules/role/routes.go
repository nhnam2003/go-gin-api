package role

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
	roleCache cache.RoleCache,
) Repository {
	repo := newRepository(db)
	svc := newService(repo, roleCache)
	h := newHandler(svc)

	roles := rg.Group("/roles")
	{
		roles.POST("",
			middleware.RequirePermission(domain.ModuleRole, []domain.PrivilegeAction{domain.ActionAdd}, repo, roleCache),
			h.CreateRole)

		roles.GET("",
			middleware.RequirePermission(domain.ModuleRole, []domain.PrivilegeAction{domain.ActionViewList, domain.ActionRoleGetList}, repo, roleCache),
			h.ListRoles)

		roles.GET("/:id",
			middleware.RequirePermission(domain.ModuleRole, []domain.PrivilegeAction{domain.ActionViewDetail}, repo, roleCache),
			h.GetRole)

		roles.PATCH("/:id/permissions",
			middleware.RequirePermission(domain.ModuleRole, []domain.PrivilegeAction{domain.ActionEdit}, repo, roleCache),
			h.UpdatePermissions)

		roles.DELETE("/:id",
			middleware.RequirePermission(domain.ModuleRole, []domain.PrivilegeAction{domain.ActionDelete}, repo, roleCache),
			h.DeleteRole)
	}

	return repo
}
