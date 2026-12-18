package gorm

import (
	"context"
	"errors"
	"time"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type securityRepository struct{ db *gorm.DB }

func NewSecurityRepository(db *gorm.DB) repositories.SecurityRepository {
	return &securityRepository{db: db}
}

func (r *securityRepository) CreateToken(ctx context.Context, t *entities.VerificationToken) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *securityRepository) FindUsableToken(ctx context.Context, purpose, hash string, now time.Time) (*entities.VerificationToken, error) {
	var t entities.VerificationToken
	err := r.db.WithContext(ctx).
		Where("purpose = ? AND token_hash = ? AND used_at IS NULL AND expires_at > ?", purpose, hash, now).
		First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrInvalidToken
	}
	return &t, err
}

func (r *securityRepository) ConsumeToken(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Model(&entities.VerificationToken{}).
		Where("id = ? AND used_at IS NULL", id).Update("used_at", time.Now())
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain_errors.ErrInvalidToken
	}
	return nil
}

func (r *securityRepository) InvalidateTokens(ctx context.Context, userID uuid.UUID, purpose string) error {
	return r.db.WithContext(ctx).Model(&entities.VerificationToken{}).
		Where("user_id = ? AND purpose = ? AND used_at IS NULL", userID, purpose).
		Update("used_at", time.Now()).Error
}

func (r *securityRepository) ReplaceBackupCodes(ctx context.Context, userID uuid.UUID, hashes []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&entities.MFABackupCode{}).Error; err != nil {
			return err
		}
		for _, h := range hashes {
			if err := tx.Create(&entities.MFABackupCode{UserID: userID, CodeHash: h}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *securityRepository) ConsumeBackupCode(ctx context.Context, userID uuid.UUID, hash string) (bool, error) {
	res := r.db.WithContext(ctx).Model(&entities.MFABackupCode{}).
		Where("user_id = ? AND code_hash = ? AND used_at IS NULL", userID, hash).
		Update("used_at", time.Now())
	return res.RowsAffected == 1, res.Error
}

func (r *securityRepository) CountBackupCodes(ctx context.Context, userID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&entities.MFABackupCode{}).
		Where("user_id = ? AND used_at IS NULL", userID).Count(&n).Error
	return n, err
}

func (r *securityRepository) DeleteBackupCodes(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entities.MFABackupCode{}).Error
}
