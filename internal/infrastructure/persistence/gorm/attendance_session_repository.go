package gorm

import (
	"context"
	"errors"
	"strings"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type attendanceSessionRepository struct {
	db *gorm.DB
}

func NewAttendanceSessionRepository(db *gorm.DB) repositories.AttendanceSessionRepository {
	return &attendanceSessionRepository{db: db}
}

func (r *attendanceSessionRepository) Create(ctx context.Context, session *entities.AttendanceSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *attendanceSessionRepository) GetByID(ctx context.Context, id uint) (*entities.AttendanceSession, error) {
	var session entities.AttendanceSession
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Preload("Classroom.Enrollments").
		Preload("Records").
		Preload("Records.Student").
		First(&session, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrSessionNotFound
	}
	return &session, err
}

func (r *attendanceSessionRepository) GetActiveByClassID(ctx context.Context, classID uint) (*entities.AttendanceSession, error) {
	var session entities.AttendanceSession
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Where("class_id = ? AND is_active = ?", classID, true).
		Order("started_at DESC").
		First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrSessionNotFound
	}
	return &session, err
}

func (r *attendanceSessionRepository) GetActiveByCode(ctx context.Context, code string) (*entities.AttendanceSession, error) {
	var session entities.AttendanceSession
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Where("UPPER(attendance_code) = ? AND is_active = ?", strings.ToUpper(strings.TrimSpace(code)), true).
		Order("started_at DESC").
		First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrSessionClosed
	}
	return &session, err
}

func (r *attendanceSessionRepository) Update(ctx context.Context, session *entities.AttendanceSession) error {
	return r.db.WithContext(ctx).Save(session).Error
}

func (r *attendanceSessionRepository) ListByTeacherID(ctx context.Context, teacherID uuid.UUID) ([]entities.AttendanceSession, error) {
	var sessions []entities.AttendanceSession
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Preload("Classroom.Enrollments").
		Preload("Records").
		Preload("Records.Student").
		Joins("JOIN classrooms ON classrooms.id = attendance_sessions.class_id AND classrooms.deleted_at IS NULL").
		Where("classrooms.teacher_id = ?", teacherID).
		Order("attendance_sessions.started_at DESC").
		Find(&sessions).Error
	return sessions, err
}

func (r *attendanceSessionRepository) ListByClassID(ctx context.Context, classID uint) ([]entities.AttendanceSession, error) {
	var sessions []entities.AttendanceSession
	err := r.db.WithContext(ctx).
		Preload("Classroom").
		Preload("Classroom.Enrollments").
		Preload("Records").
		Preload("Records.Student").
		Where("class_id = ?", classID).
		Order("started_at DESC").
		Find(&sessions).Error
	return sessions, err
}

func (r *attendanceSessionRepository) FindByClassAndDate(ctx context.Context, classID uint, sessionDate string) (*entities.AttendanceSession, error) {
	var session entities.AttendanceSession
	err := r.db.WithContext(ctx).
		Where("class_id = ? AND session_date = ?", classID, sessionDate).
		Order("started_at DESC").
		First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrSessionNotFound
	}
	return &session, err
}
