package role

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
	Create(ctx context.Context, role *domain.Role) error
	GetByID(ctx context.Context, id string) (*domain.Role, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Role, error)
	List(ctx context.Context) ([]*domain.Role, error)
	Update(ctx context.Context, role *domain.Role) error
	UpdatePermissions(ctx context.Context, id string, permissions []string) error
	Delete(ctx context.Context, id string) error
}

type repository struct {
	db *firestore.Client
}

func newRepository(db *firestore.Client) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, role *domain.Role) error {
	now := time.Now().UTC()
	role.CreatedAt = now
	role.UpdatedAt = now

	doc := r.db.Collection("roles").NewDoc()
	role.ID = doc.ID

	_, err := doc.Set(ctx, role)
	return err
}

func (r *repository) GetByID(ctx context.Context, id string) (*domain.Role, error) {
	doc, err := r.db.Collection("roles").Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, domain.ErrRoleNotFound
		}
		return nil, err
	}
	return docToRole(doc)
}

func (r *repository) GetBySlug(ctx context.Context, slug string) (*domain.Role, error) {
	iter := r.db.Collection("roles").Where("slug", "==", slug).Limit(1).Documents(ctx)
	doc, err := iter.Next()
	if err != nil {
		if err == iterator.Done {
			return nil, domain.ErrRoleNotFound
		}
		return nil, err
	}
	return docToRole(doc)
}

func (r *repository) List(ctx context.Context) ([]*domain.Role, error) {
	iter := r.db.Collection("roles").OrderBy("name", firestore.Asc).Documents(ctx)
	var roles []*domain.Role
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		role, err := docToRole(doc)
		if err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func (r *repository) Update(ctx context.Context, role *domain.Role) error {
	role.UpdatedAt = time.Now().UTC()
	_, err := r.db.Collection("roles").Doc(role.ID).Set(ctx, role)
	return err
}

func (r *repository) UpdatePermissions(ctx context.Context, id string, permissions []string) error {
	_, err := r.db.Collection("roles").Doc(id).Update(ctx, []firestore.Update{
		{Path: "permissions", Value: permissions},
		{Path: "updated_at", Value: time.Now().UTC()},
	})
	return err
}

func (r *repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Collection("roles").Doc(id).Delete(ctx)
	return err
}

func docToRole(doc *firestore.DocumentSnapshot) (*domain.Role, error) {
	var role domain.Role
	if err := doc.DataTo(&role); err != nil {
		return nil, err
	}
	role.ID = doc.Ref.ID
	return &role, nil
}
