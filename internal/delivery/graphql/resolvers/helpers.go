package resolvers

import (
	"fmt"
	"time"

	"go-gin-api/internal/delivery/graphql/models"
	dbModels "go-gin-api/internal/models"
)

func mapUser(dbUser *dbModels.User) *models.User {
	if dbUser == nil {
		return nil
	}
	return &models.User{
		ID:        fmt.Sprintf("%d", dbUser.ID),
		Email:     dbUser.Email,
		Name:      dbUser.Name,
		CreatedAt: dbUser.CreatedAt.Format(time.RFC3339),
		UpdatedAt: dbUser.UpdatedAt.Format(time.RFC3339),
	}
}
