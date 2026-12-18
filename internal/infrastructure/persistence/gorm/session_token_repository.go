package gorm

import (
	"context"
	"time"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type sessionTokenRepository struct {
	db *gorm.DB
}

func NewSessionTokenRepository(db *gorm.DB) repositories.SessionTokenRepository {
	return &sessionTokenRepository{db: db}
}

func (r *sessionTokenRepository) Create(ctx context.Context, session *entities.Session) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *sessionTokenRepository) FindActiveByUserID(ctx context.Context, userID uuid.UUID) ([]entities.Session, error) {
	var sessions []entities.Session
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND active = ? AND expires_at > ?", userID, true, time.Now()).
		Order("last_used_at DESC").Find(&sessions).Error
	return sessions, err
}

func (r *sessionTokenRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Session, error) {
	var s entities.Session
	if err := r.db.WithContext(ctx).First(&s, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// FindByTokenHash also returns revoked sessions so token reuse can be detected.
func (r *sessionTokenRepository) FindByTokenHash(ctx context.Context, hash string) (*entities.Session, error) {
	var s entities.Session
	if err := r.db.WithContext(ctx).First(&s, "refresh_token_hash = ?", hash).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *sessionTokenRepository) Touch(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&entities.Session{}).Where("id = ?", id).
		Update("last_used_at", time.Now()).Error
}

func revokeUpdates(reason string) map[string]interface{} {
	now := time.Now()
	return map[string]interface{}{"active": false, "terminated_at": &now, "revoked_reason": reason}
}

// Revoke ends one session row (reason "rotated" keeps its access token usable until expiry).
func (r *sessionTokenRepository) Revoke(ctx context.Context, id uuid.UUID, reason string) error {
	return r.db.WithContext(ctx).Model(&entities.Session{}).Where("id = ?", id).
		Updates(revokeUpdates(reason)).Error
}

// revocable matches rows that are active or merely rotated, so stale access
// tokens of rotated rows also stop working after a logout or theft response.
const revocable = "(active = ? OR revoked_reason = 'rotated')"

func (r *sessionTokenRepository) RevokeFamily(ctx context.Context, familyID uuid.UUID, reason string) error {
	return r.db.WithContext(ctx).Model(&entities.Session{}).
		Where("family_id = ? AND "+revocable, familyID, true).Updates(revokeUpdates(reason)).Error
}

func (r *sessionTokenRepository) RevokeAllByUserID(ctx context.Context, userID uuid.UUID, reason string) error {
	return r.db.WithContext(ctx).Model(&entities.Session{}).
		Where("user_id = ? AND "+revocable, userID, true).Updates(revokeUpdates(reason)).Error
}

func (r *sessionTokenRepository) RevokeOthers(ctx context.Context, userID, keepFamily uuid.UUID, reason string) error {
	return r.db.WithContext(ctx).Model(&entities.Session{}).
		Where("user_id = ? AND family_id <> ? AND "+revocable, userID, keepFamily, true).
		Updates(revokeUpdates(reason)).Error
}
