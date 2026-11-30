package gorm

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"gorm.io/gorm"
)

type campusEventRepository struct {
	db *gorm.DB
}

func NewCampusEventRepository(db *gorm.DB) repositories.CampusEventRepository {
	return &campusEventRepository{db: db}
}

func (r *campusEventRepository) Create(ctx context.Context, event *entities.CampusEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *campusEventRepository) ListAll(ctx context.Context) ([]entities.CampusEvent, error) {
	var events []entities.CampusEvent
	err := r.db.WithContext(ctx).Order("date ASC").Find(&events).Error
	return events, err
}
