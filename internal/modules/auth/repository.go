package auth

import (
	"context"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"backend/internal/domain"
)

type Repository interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
}

type repository struct {
	db *firestore.Client
}

func newRepository(db *firestore.Client) Repository {
	return &repository{db: db}
}

func (r *repository) CreateUser(ctx context.Context, user *domain.User) error {
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now

	doc := r.db.Collection("users").NewDoc()
	user.ID = doc.ID

	_, err := doc.Set(ctx, user)
	return err
}

func (r *repository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	iter := r.db.Collection("users").Where("email", "==", email).Limit(1).Documents(ctx)
	doc, err := iter.Next()
	if err != nil {
		if err == iterator.Done {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	if status.Code(err) == codes.NotFound {
		return nil, domain.ErrUserNotFound
	}

	var user domain.User
	if err := doc.DataTo(&user); err != nil {
		return nil, err
	}
	user.ID = doc.Ref.ID
	return &user, nil
}
