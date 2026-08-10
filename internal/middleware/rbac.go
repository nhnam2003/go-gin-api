package middleware

import (
	"context"

	"github.com/gin-gonic/gin"

	"backend/internal/domain"
	"backend/pkg/cache"
	"backend/pkg/response"
)

type RoleRepository interface {
	GetBySlug(ctx context.Context, slug string) (*domain.Role, error)
}

func RequirePermission(module domain.PrivilegeModule, actions []domain.PrivilegeAction, roleRepo RoleRepository, roleCache cache.RoleCache) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawRoles, exists := c.Get(CtxKeyRoles)
		if !exists {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		roles, ok := rawRoles.([]string)
		if !ok || len(roles) == 0 {
			response.Forbidden(c)
			c.Abort()
			return
		}

		for _, slug := range roles {
			if slug == "admin" {
				c.Next()
				return
			}
		}

		for _, slug := range roles {
			role, hit := roleCache.Get(slug)
			if !hit {
				var err error
				role, err = roleRepo.GetBySlug(c.Request.Context(), slug)
				if err != nil {
					continue
				}
				roleCache.Set(slug, role)
			}

			for _, action := range actions {
				permKey := string(module) + "-" + string(action)
				for _, userPerm := range role.Permissions {
					if userPerm == permKey {
						c.Next()
						return
					}
				}
			}
		}

		response.Forbidden(c)
		c.Abort()
	}
}

func IsAdmin(c *gin.Context) bool {
	rawRoles, exists := c.Get(CtxKeyRoles)
	if !exists {
		return false
	}
	roles, ok := rawRoles.([]string)
	if !ok {
		return false
	}
	for _, r := range roles {
		if r == "admin" {
			return true
		}
	}
	return false
}

func CheckPrivilege(c *gin.Context, module domain.PrivilegeModule, action domain.PrivilegeAction, roleRepo RoleRepository, roleCache cache.RoleCache) bool {
	if IsAdmin(c) {
		return true
	}

	rawRoles, exists := c.Get(CtxKeyRoles)
	if !exists {
		return false
	}
	roles, ok := rawRoles.([]string)
	if !ok {
		return false
	}

	permKey := string(module) + "-" + string(action)

	for _, slug := range roles {
		role, hit := roleCache.Get(slug)
		if !hit {
			var err error
			role, err = roleRepo.GetBySlug(c.Request.Context(), slug)
			if err != nil {
				continue
			}
			roleCache.Set(slug, role)
		}
		for _, userPerm := range role.Permissions {
			if userPerm == permKey {
				return true
			}
		}
	}
	return false
}
