package gorm

import (
	"context"
	"errors"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type excuseRequestRepository struct {
	db *gorm.DB
}

func NewExcuseRequestRepository(db *gorm.DB) repositories.ExcuseRequestRepository {
	return &excuseRequestRepository{db: db}
}

func (r *excuseRequestRepository) Create(ctx context.Context, req *entities.ExcuseRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *excuseRequestRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.ExcuseRequest, error) {
	var req entities.ExcuseRequest
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Preload("Student").
		First(&req, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrNotFound
	}
	return &req, err
}

func (r *excuseRequestRepository) Update(ctx context.Context, req *entities.ExcuseRequest) error {
	return r.db.WithContext(ctx).Save(req).Error
}

func (r *excuseRequestRepository) ListByTeacherID(ctx context.Context, teacherID uuid.UUID) ([]entities.ExcuseRequest, error) {
	var items []entities.ExcuseRequest
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Preload("Student").
		Joins("JOIN classrooms ON classrooms.id = excuse_requests.class_id AND classrooms.deleted_at IS NULL").
		Where("classrooms.teacher_id = ?", teacherID).
		Order("excuse_requests.created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *excuseRequestRepository) ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entities.ExcuseRequest, error) {
	var items []entities.ExcuseRequest
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Preload("Student").
		Where("student_id = ?", studentID).
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}
