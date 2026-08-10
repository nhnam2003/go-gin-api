package user

import (
	"context"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"backend/internal/domain"
)

type Repository interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id string) error
	UpdateRoles(ctx context.Context, id string, roles []string) error
}

type repository struct {
	db *firestore.Client
}

func newRepository(db *firestore.Client) Repository {
	return &repository{db: db}
}

func (r *repository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	doc, err := r.db.Collection("users").Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}

	var user domain.User
	if err := doc.DataTo(&user); err != nil {
		return nil, err
	}
	user.ID = doc.Ref.ID
	return &user, nil
}

func (r *repository) Update(ctx context.Context, user *domain.User) error {
	user.UpdatedAt = time.Now().UTC()
	_, err := r.db.Collection("users").Doc(user.ID).Set(ctx, user)
	return err
}

func (r *repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Collection("users").Doc(id).Delete(ctx)
	return err
}

func (r *repository) UpdateRoles(ctx context.Context, id string, roles []string) error {
	_, err := r.db.Collection("users").Doc(id).Update(ctx, []firestore.Update{
		{Path: "roles", Value: roles},
		{Path: "updated_at", Value: time.Now().UTC()},
	})
	return err
}
