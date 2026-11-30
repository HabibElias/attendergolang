package repositories

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/google/uuid"
)

type SessionTokenRepository interface {
	Create(ctx context.Context, session *entities.Session) error
	FindActiveByUserID(ctx context.Context, userID uuid.UUID) ([]entities.Session, error)
	Revoke(ctx context.Context, id uuid.UUID) error
	RevokeAllByUserID(ctx context.Context, userID uuid.UUID) error
}
