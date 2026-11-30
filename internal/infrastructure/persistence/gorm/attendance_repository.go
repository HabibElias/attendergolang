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

type attendanceRepository struct {
	db *gorm.DB
}

func NewAttendanceRepository(db *gorm.DB) repositories.AttendanceRepository {
	return &attendanceRepository{db: db}
}

func (r *attendanceRepository) Create(ctx context.Context, record *entities.AttendanceRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *attendanceRepository) Update(ctx context.Context, record *entities.AttendanceRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}

func (r *attendanceRepository) FindBySessionAndStudent(ctx context.Context, sessionID uint, studentID uuid.UUID) (*entities.AttendanceRecord, error) {
	var record entities.AttendanceRecord
	err := r.db.WithContext(ctx).
		Preload("Student").
		Where("session_id = ? AND student_id = ?", sessionID, studentID).
		First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrNotFound
	}
	return &record, err
}

func (r *attendanceRepository) ExistsBySessionAndStudent(ctx context.Context, sessionID uint, studentID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entities.AttendanceRecord{}).
		Where("session_id = ? AND student_id = ?", sessionID, studentID).
		Count(&count).Error
	return count > 0, err
}

func (r *attendanceRepository) ListBySessionID(ctx context.Context, sessionID uint) ([]entities.AttendanceRecord, error) {
	var records []entities.AttendanceRecord
	err := r.db.WithContext(ctx).
		Preload("Student").
		Where("session_id = ?", sessionID).
		Order("checked_in_at DESC").
		Find(&records).Error
	return records, err
}

func (r *attendanceRepository) ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entities.AttendanceRecord, error) {
	var records []entities.AttendanceRecord
	err := r.db.WithContext(ctx).
		Preload("Session").
		Preload("Session.Classroom").
		Where("student_id = ?", studentID).
		Order("created_at DESC").
		Find(&records).Error
	return records, err
}

func (r *attendanceRepository) ListByClassID(ctx context.Context, classID uint) ([]entities.AttendanceRecord, error) {
	var records []entities.AttendanceRecord
	err := r.db.WithContext(ctx).
		Preload("Student").
		Where("class_id = ?", classID).
		Order("created_at DESC").
		Find(&records).Error
	return records, err
}
