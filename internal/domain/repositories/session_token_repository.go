package repositories

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/google/uuid"
)

type SessionTokenRepository interface {
	Create(ctx context.Context, session *entities.Session) error
	FindActiveByUserID(ctx context.Context, userID uuid.UUID) ([]entities.Session, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Session, error)
	FindByTokenHash(ctx context.Context, hash string) (*entities.Session, error)
	Touch(ctx context.Context, id uuid.UUID) error
	Revoke(ctx context.Context, id uuid.UUID, reason string) error
	RevokeFamily(ctx context.Context, familyID uuid.UUID, reason string) error
	RevokeAllByUserID(ctx context.Context, userID uuid.UUID, reason string) error
	RevokeOthers(ctx context.Context, userID, keepFamily uuid.UUID, reason string) error
}
