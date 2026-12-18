package gorm

import (
	"context"
	"sync"
	"time"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"gorm.io/gorm"
)

// GenesisHash anchors the audit hash chain.
const GenesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

type auditRepository struct {
	db *gorm.DB
	mu sync.Mutex
}

func NewAuditRepository(db *gorm.DB) repositories.AuditRepository {
	return &auditRepository{db: db}
}

// Append serializes writers so each entry links to the previous hash.
func (r *auditRepository) Append(ctx context.Context, build func(prevHash string) (*entities.AuditLog, error)) (*entities.AuditLog, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var entry *entities.AuditLog
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var last entities.AuditLog
		prev := GenesisHash
		if err := tx.Order("id DESC").Limit(1).Find(&last).Error; err != nil {
			return err
		}
		if last.ID != 0 {
			prev = last.Hash
		}
		built, err := build(prev)
		if err != nil {
			return err
		}
		entry = built
		return tx.Create(entry).Error
	})
	return entry, err
}

func (r *auditRepository) List(ctx context.Context, f repositories.AuditFilter) ([]entities.AuditLog, error) {
	q := r.db.WithContext(ctx).Order("id DESC")
	if f.Category != "" {
		q = q.Where("category = ?", f.Category)
	}
	if f.Outcome != "" {
		q = q.Where("outcome = ?", f.Outcome)
	}
	if f.Actor != "" {
		q = q.Where("actor_email LIKE ? OR actor_id = ?", "%"+f.Actor+"%", f.Actor)
	}
	if f.BeforeID > 0 {
		q = q.Where("id < ?", f.BeforeID)
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var out []entities.AuditLog
	err := q.Limit(limit).Find(&out).Error
	return out, err
}

// Walk streams entries in insertion order in batches.
func (r *auditRepository) Walk(ctx context.Context, fn func(entities.AuditLog) error) error {
	var batch []entities.AuditLog
	return r.db.WithContext(ctx).Order("id ASC").FindInBatches(&batch, 500, func(_ *gorm.DB, _ int) error {
		for _, e := range batch {
			if err := fn(e); err != nil {
				return err
			}
		}
		return nil
	}).Error
}

// CountSince counts events for an action where field (actor_email or ip) matches.
func (r *auditRepository) CountSince(ctx context.Context, action, field, value string, since time.Time) (int64, error) {
	if field != "actor_email" && field != "ip" && field != "actor_id" {
		field = "actor_email"
	}
	var n int64
	err := r.db.WithContext(ctx).Model(&entities.AuditLog{}).
		Where("action = ? AND "+field+" = ? AND occurred_at > ?", action, value, since).Count(&n).Error
	return n, err
}
