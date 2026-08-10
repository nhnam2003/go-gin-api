package service

import (
	"context"

	"backend/internal/models"
	"backend/internal/repository"
	"backend/pkg/jwt"
	"backend/pkg/utils"
)

type AuthService interface {
	Register(ctx context.Context, email, password, name string) (*models.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(repo repository.UserRepository) AuthService {
	return &authService{userRepo: repo}
}

func (s *authService) Register(ctx context.Context, email, password, name string) (*models.User, error) {
	_, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil {
		return nil, utils.ErrUserAlreadyExists
	}
	if err != nil && err != utils.ErrUserNotFound {
		return nil, err
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Email:    email,
		Password: hashedPassword,
		Name:     name,
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", utils.ErrInvalidCredentials
	}

	if !utils.CheckPasswordHash(password, user.Password) {
		return "", utils.ErrInvalidCredentials
	}

	token, err := jwt.GenerateToken(user.ID)
	if err != nil {
		return "", utils.ErrInternalServer
	}

	return token, nil
}
