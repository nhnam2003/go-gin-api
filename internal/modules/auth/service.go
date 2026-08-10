package auth

import (
	"context"

	"backend/internal/config"
	"backend/internal/domain"
	"backend/pkg/hash"
	"backend/pkg/jwt"
)

type LoginResponse struct {
	Token string               `json:"token"`
	User  *domain.UserResponse `json:"user"`
}

type Service interface {
	Register(ctx context.Context, email, password, name string) (*domain.UserResponse, error)
	Login(ctx context.Context, email, password string, roleRepo RoleRepository) (*LoginResponse, error)
}

type RoleRepository interface {
	GetBySlug(ctx context.Context, slug string) (*domain.Role, error)
}

type service struct {
	repo Repository
	cfg  *config.Config
}

func newService(repo Repository, cfg *config.Config) Service {
	return &service{repo: repo, cfg: cfg}
}

func (s *service) Register(ctx context.Context, email, password, name string) (*domain.UserResponse, error) {
	_, err := s.repo.GetUserByEmail(ctx, email)
	if err == nil {
		return nil, domain.ErrUserAlreadyExists
	}
	if err != domain.ErrUserNotFound {
		return nil, err
	}

	hashedPw, err := hash.Password(password)
	if err != nil {
		return nil, domain.ErrInternalServer
	}

	user := &domain.User{
		Email:    email,
		Password: hashedPw,
		Name:     name,
		Roles:    []string{},
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return user.ToResponse([]string{}), nil
}

func (s *service) Login(ctx context.Context, email, password string, roleRepo RoleRepository) (*LoginResponse, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	if !hash.CheckPassword(password, user.Password) {
		return nil, domain.ErrInvalidCredentials
	}

	token, err := jwt.GenerateToken(user.ID, user.Roles, s.cfg.JWTSecret)
	if err != nil {
		return nil, domain.ErrInternalServer
	}

	permissions := []string{}
	if len(user.Roles) > 0 && roleRepo != nil {
		permMap := make(map[string]bool)
		for _, slug := range user.Roles {
			if slug == "admin" {
				continue
			}
			role, err := roleRepo.GetBySlug(ctx, slug)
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

	return &LoginResponse{
		Token: token,
		User:  user.ToResponse(permissions),
	}, nil
}
