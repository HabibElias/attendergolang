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
	"gorm.io/gorm/clause"
)

type governanceRepository struct{ db *gorm.DB }

func NewGovernanceRepository(db *gorm.DB) repositories.GovernanceRepository {
	return &governanceRepository{db: db}
}

func (r *governanceRepository) CreateRoleRequest(ctx context.Context, req *entities.RoleChangeRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *governanceRepository) GetRoleRequest(ctx context.Context, id uuid.UUID) (*entities.RoleChangeRequest, error) {
	var req entities.RoleChangeRequest
	err := r.db.WithContext(ctx).Preload("Target").Preload("Requester").First(&req, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrNotFound
	}
	return &req, err
}

func (r *governanceRepository) UpdateRoleRequest(ctx context.Context, req *entities.RoleChangeRequest) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Save(req).Error
}

func (r *governanceRepository) ListRoleRequests(ctx context.Context, status string, userID *uuid.UUID) ([]entities.RoleChangeRequest, error) {
	q := r.db.WithContext(ctx).Preload("Target").Preload("Requester")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if userID != nil {
		q = q.Where("target_user_id = ? OR requested_by = ?", *userID, *userID)
	}
	var out []entities.RoleChangeRequest
	err := q.Order("created_at DESC").Limit(200).Find(&out).Error
	return out, err
}

func (r *governanceRepository) HasPendingRoleRequest(ctx context.Context, targetID uuid.UUID) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&entities.RoleChangeRequest{}).
		Where("target_user_id = ? AND status = ?", targetID, entities.RoleRequestPending).Count(&n).Error
	return n > 0, err
}

func (r *governanceRepository) CreateAccessReview(ctx context.Context, rev *entities.AccessReview) error {
	return r.db.WithContext(ctx).Create(rev).Error
}

func (r *governanceRepository) LatestAccessReview(ctx context.Context) (*entities.AccessReview, error) {
	var rev entities.AccessReview
	err := r.db.WithContext(ctx).Order("created_at DESC").First(&rev).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rev, err
}

func (r *governanceRepository) CreateAlert(ctx context.Context, a *entities.SecurityAlert) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *governanceRepository) RecentAlertExists(ctx context.Context, alertType, subject string, since time.Time) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&entities.SecurityAlert{}).
		Where("type = ? AND subject = ? AND created_at > ?", alertType, subject, since).Count(&n).Error
	return n > 0, err
}

func (r *governanceRepository) ListAlerts(ctx context.Context, status string, limit int) ([]entities.SecurityAlert, error) {
	q := r.db.WithContext(ctx).Order("created_at DESC")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var out []entities.SecurityAlert
	err := q.Limit(limit).Find(&out).Error
	return out, err
}

func (r *governanceRepository) AckAlert(ctx context.Context, id, by uuid.UUID) error {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&entities.SecurityAlert{}).Where("id = ? AND status = ?", id, entities.AlertOpen).
		Updates(map[string]interface{}{"status": entities.AlertAcknowledged, "ack_by": by, "ack_at": &now})
	if res.Error == nil && res.RowsAffected == 0 {
		return domain_errors.ErrNotFound
	}
	return res.Error
}

func (r *governanceRepository) GetState(ctx context.Context, key string) (string, error) {
	var s entities.SystemState
	err := r.db.WithContext(ctx).First(&s, "key = ?", key).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return s.Value, err
}

func (r *governanceRepository) SetState(ctx context.Context, key, value string) error {
	return r.db.WithContext(ctx).Save(&entities.SystemState{Key: key, Value: value, UpdatedAt: time.Now()}).Error
}
