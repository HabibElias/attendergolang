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

type joinRequestRepository struct {
	db *gorm.DB
}

func NewJoinRequestRepository(db *gorm.DB) repositories.JoinRequestRepository {
	return &joinRequestRepository{db: db}
}

func (r *joinRequestRepository) CreateOrReopen(ctx context.Context, req *entities.CourseJoinRequest) error {
	var existing entities.CourseJoinRequest
	err := r.db.WithContext(ctx).
		Where("class_id = ? AND student_id = ?", req.ClassID, req.StudentID).
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.db.WithContext(ctx).Create(req).Error
	}
	if err != nil {
		return err
	}
	existing.Status = req.Status
	existing.Note = req.Note
	existing.ReviewedBy = nil
	existing.ReviewedAt = nil
	if err := r.db.WithContext(ctx).Save(&existing).Error; err != nil {
		return err
	}
	*req = existing
	return nil
}

func (r *joinRequestRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.CourseJoinRequest, error) {
	var item entities.CourseJoinRequest
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Preload("Classroom.Teacher").
		Preload("Student").
		First(&item, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrNotFound
	}
	return &item, err
}

func (r *joinRequestRepository) GetByClassAndStudent(ctx context.Context, classID uint, studentID uuid.UUID) (*entities.CourseJoinRequest, error) {
	var item entities.CourseJoinRequest
	err := r.db.WithContext(ctx).
		First(&item, "class_id = ? AND student_id = ?", classID, studentID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrNotFound
	}
	return &item, err
}

func (r *joinRequestRepository) ListByTeacherID(ctx context.Context, teacherID uuid.UUID) ([]entities.CourseJoinRequest, error) {
	var items []entities.CourseJoinRequest
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Preload("Classroom.Teacher").
		Preload("Student").
		Joins("JOIN classrooms ON classrooms.id = course_join_requests.class_id AND classrooms.deleted_at IS NULL").
		Where("classrooms.teacher_id = ?", teacherID).
		Order("course_join_requests.created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *joinRequestRepository) ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entities.CourseJoinRequest, error) {
	var items []entities.CourseJoinRequest
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Preload("Classroom.Teacher").
		Preload("Student").
		Joins("JOIN classrooms ON classrooms.id = course_join_requests.class_id AND classrooms.deleted_at IS NULL").
		Where("course_join_requests.student_id = ?", studentID).
		Order("course_join_requests.created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *joinRequestRepository) Update(ctx context.Context, req *entities.CourseJoinRequest) error {
	return r.db.WithContext(ctx).Save(req).Error
}
