package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"backend/internal/config"
	"backend/pkg/jwt"
	"backend/pkg/response"
)

const (
	CtxKeyUserID   = "user_id"
	CtxKeyRoles = "roles"
)

func RequireAuth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		tokenString := header
		if strings.HasPrefix(header, "Bearer ") {
			tokenString = strings.TrimPrefix(header, "Bearer ")
		}

		claims, err := jwt.ValidateToken(tokenString, cfg.JWTSecret)
		if err != nil {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		c.Set(CtxKeyUserID, claims.UserID)
		c.Set(CtxKeyRoles, claims.Roles)
		c.Next()
	}
}
