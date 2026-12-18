package gorm

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *entities.User) error {
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain_errors.ErrUserAlreadyExists
		}
		return err
	}
	return nil
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	var user entities.User
	err := r.db.WithContext(ctx).First(&user, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrUserNotFound
	}
	return &user, err
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	var user entities.User
	err := r.db.WithContext(ctx).
		First(&user, "email = ?", strings.ToLower(strings.TrimSpace(email))).
		Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrUserNotFound
	}
	return &user, err
}

func (r *userRepository) Update(ctx context.Context, user *entities.User) error {
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	if err := r.db.WithContext(ctx).Save(user).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain_errors.ErrConflict
		}
		return err
	}
	return nil
}

func (r *userRepository) ListByRole(ctx context.Context, role string) ([]entities.User, error) {
	var users []entities.User
	err := r.db.WithContext(ctx).Where("role = ?", role).Order("full_name ASC").Find(&users).Error
	return users, err
}

func (r *userRepository) UpdateFields(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&entities.User{}).Where("id = ?", id).Updates(fields).Error
}

func (r *userRepository) List(ctx context.Context, f repositories.UserFilter) ([]entities.User, error) {
	q := r.db.WithContext(ctx).Model(&entities.User{})
	if f.Role != "" {
		q = q.Where("role = ?", f.Role)
	}
	if term := strings.TrimSpace(strings.ToLower(f.Query)); term != "" {
		like := "%" + term + "%"
		q = q.Where("LOWER(email) LIKE ? OR LOWER(full_name) LIKE ?", like, like)
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var users []entities.User
	err := q.Order("created_at DESC").Limit(limit).Find(&users).Error
	return users, err
}

// ListStalePrivileged returns active privileged users with no login since before.
func (r *userRepository) ListStalePrivileged(ctx context.Context, roles []string, before time.Time) ([]entities.User, error) {
	var users []entities.User
	err := r.db.WithContext(ctx).
		Where("role IN ? AND disabled = ?", roles, false).
		Where("(last_login_at IS NULL AND created_at < ?) OR last_login_at < ?", before, before).
		Order("last_login_at ASC").Find(&users).Error
	return users, err
}
