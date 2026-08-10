package role

import (
	"context"

	"backend/internal/domain"
	"backend/pkg/cache"
)

type Service interface {
	CreateRole(ctx context.Context, name, slug string) (*domain.Role, error)
	ListRoles(ctx context.Context) ([]*domain.Role, error)
	GetRole(ctx context.Context, id string) (*domain.Role, error)
	UpdatePermissions(ctx context.Context, roleID string, permissions []string) (*domain.Role, error)
	DeleteRole(ctx context.Context, id string) error
}

type service struct {
	repo      Repository
	roleCache cache.RoleCache
}

func newService(repo Repository, roleCache cache.RoleCache) Service {
	return &service{repo: repo, roleCache: roleCache}
}

func (s *service) CreateRole(ctx context.Context, name, slug string) (*domain.Role, error) {
	existing, err := s.repo.GetBySlug(ctx, slug)
	if err == nil && existing != nil {
		return nil, domain.ErrRoleSlugExists
	}
	if err != domain.ErrRoleNotFound {
		return nil, err
	}

	role := &domain.Role{
		Name:        name,
		Slug:        slug,
		Permissions: []string{},
	}
	if err := s.repo.Create(ctx, role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *service) ListRoles(ctx context.Context) ([]*domain.Role, error) {
	return s.repo.List(ctx)
}

func (s *service) GetRole(ctx context.Context, id string) (*domain.Role, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) UpdatePermissions(ctx context.Context, roleID string, permissions []string) (*domain.Role, error) {
	role, err := s.repo.GetByID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	if err := s.repo.UpdatePermissions(ctx, roleID, permissions); err != nil {
		return nil, err
	}

	s.roleCache.Invalidate(role.Slug)

	role.Permissions = permissions
	return role, nil
}

func (s *service) DeleteRole(ctx context.Context, id string) error {
	role, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	s.roleCache.Invalidate(role.Slug)
	return nil
}
