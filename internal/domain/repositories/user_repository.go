package repositories

import (
	"context"
	"time"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/google/uuid"
)

// UserFilter narrows admin user listings.
type UserFilter struct {
	Query string
	Role  string
	Limit int
}

type UserRepository interface {
	Create(ctx context.Context, user *entities.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	Update(ctx context.Context, user *entities.User) error
	UpdateFields(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error
	ListByRole(ctx context.Context, role string) ([]entities.User, error)
	List(ctx context.Context, f UserFilter) ([]entities.User, error)
	ListStalePrivileged(ctx context.Context, roles []string, before time.Time) ([]entities.User, error)
}
