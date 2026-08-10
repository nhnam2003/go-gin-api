package user

import (
	"context"

	"backend/internal/domain"
)

type RoleRepository interface {
	GetBySlug(ctx context.Context, slug string) (*domain.Role, error)
}

type Service interface {
	GetUser(ctx context.Context, id string) (*domain.UserResponse, error)
	GetMe(ctx context.Context, id string) (*domain.UserResponse, error)
	UpdateUser(ctx context.Context, id, name string) (*domain.UserResponse, error)
	DeleteUser(ctx context.Context, id string) error
	AssignRoles(ctx context.Context, userID string, roles []string) error
}

type service struct {
	repo     Repository
	roleRepo RoleRepository
}

func newService(repo Repository, roleRepo RoleRepository) Service {
	return &service{repo: repo, roleRepo: roleRepo}
}

func (s *service) GetUser(ctx context.Context, id string) (*domain.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user.ToResponse([]string{}), nil
}

func (s *service) GetMe(ctx context.Context, id string) (*domain.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	permissions := []string{}
	if len(user.Roles) > 0 && s.roleRepo != nil {
		permMap := make(map[string]bool)
		for _, slug := range user.Roles {
			if slug == "admin" {
				continue
			}
			role, err := s.roleRepo.GetBySlug(ctx, slug)
			if err == nil {
				for _, p := range role.Permissions {
					permMap[p] = true
				}
			}
		}
		for p := range permMap {
			permissions = append(permissions, p)
		}
	}

	return user.ToResponse(permissions), nil
}

func (s *service) UpdateUser(ctx context.Context, id, name string) (*domain.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.Name = name
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user.ToResponse([]string{}), nil
}

func (s *service) DeleteUser(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *service) AssignRoles(ctx context.Context, userID string, roles []string) error {
	return s.repo.UpdateRoles(ctx, userID, roles)
}
