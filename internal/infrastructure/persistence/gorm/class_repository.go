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

type classRepository struct {
	db *gorm.DB
}

func NewClassRepository(db *gorm.DB) repositories.ClassRepository {
	return &classRepository{db: db}
}

func (r *classRepository) Create(ctx context.Context, classroom *entities.Classroom) error {
	return r.db.WithContext(ctx).Create(classroom).Error
}

func (r *classRepository) GetByID(ctx context.Context, id uint) (*entities.Classroom, error) {
	var item entities.Classroom
	err := r.db.WithContext(ctx).
		Preload("Teacher").
		Preload("Schedules").
		Preload("Enrollments").
		Preload("Enrollments.Student").
		First(&item, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrClassNotFound
	}
	return &item, err
}

func (r *classRepository) GetByCode(ctx context.Context, code string) (*entities.Classroom, error) {
	var item entities.Classroom
	err := r.db.WithContext(ctx).
		Preload("Teacher").
		Preload("Schedules").
		First(&item, "UPPER(code) = ?", strings.ToUpper(strings.TrimSpace(code))).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain_errors.ErrClassNotFound
	}
	return &item, err
}

func (r *classRepository) UpdateWithSchedules(ctx context.Context, classroom *entities.Classroom, schedules []entities.ClassSchedule) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(classroom).Error; err != nil {
			return err
		}
		if err := tx.Where("class_id = ?", classroom.ID).Delete(&entities.ClassSchedule{}).Error; err != nil {
			return err
		}
		for i := range schedules {
			schedules[i].ClassID = classroom.ID
		}
		if len(schedules) > 0 {
			if err := tx.Create(&schedules).Error; err != nil {
				return err
			}
		}
		classroom.Schedules = schedules
		return nil
	})
}

func (r *classRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&entities.Classroom{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain_errors.ErrClassNotFound
	}
	return nil
}

func (r *classRepository) ListByTeacherID(ctx context.Context, teacherID uuid.UUID) ([]entities.Classroom, error) {
	var items []entities.Classroom
	err := r.db.WithContext(ctx).
		Preload("Teacher").
		Preload("Schedules").
		Preload("Enrollments").
		Where("teacher_id = ?", teacherID).
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *classRepository) ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entities.Classroom, error) {
	var items []entities.Classroom
	err := r.db.WithContext(ctx).
		Preload("Teacher").
		Preload("Schedules").
		Preload("Enrollments").
		Joins("JOIN enrollments ON enrollments.class_id = classrooms.id").
		Where("enrollments.student_id = ?", studentID).
		Order("classrooms.created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *classRepository) SearchAvailable(ctx context.Context, query string, limit int) ([]entities.Classroom, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	var items []entities.Classroom
	db := r.db.WithContext(ctx).
		Preload("Teacher").
		Preload("Schedules").
		Preload("Enrollments").
		Joins("LEFT JOIN users ON users.id = classrooms.teacher_id").
		Order("classrooms.code ASC, classrooms.created_at DESC").
		Limit(limit)

	q := strings.TrimSpace(strings.ToLower(query))
	if q != "" {
		like := "%" + q + "%"
		db = db.Where(
			"LOWER(COALESCE(classrooms.code, '')) LIKE ? OR LOWER(COALESCE(classrooms.name, '')) LIKE ? OR LOWER(COALESCE(classrooms.room, '')) LIKE ? OR LOWER(COALESCE(classrooms.instructor_name, '')) LIKE ? OR LOWER(COALESCE(users.full_name, '')) LIKE ?",
			like, like, like, like, like,
		)
	}
	err := db.Find(&items).Error
	return items, err
}

func (r *classRepository) UpsertEnrollment(ctx context.Context, enrollment *entities.Enrollment) error {
	var existing entities.Enrollment
	err := r.db.WithContext(ctx).
		Where("class_id = ? AND student_id = ?", enrollment.ClassID, enrollment.StudentID).
		First(&existing).Error
	if err == nil {
		*enrollment = existing
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.db.WithContext(ctx).Create(enrollment).Error
}

func (r *classRepository) IsStudentEnrolled(ctx context.Context, classID uint, studentID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entities.Enrollment{}).
		Where("class_id = ? AND student_id = ?", classID, studentID).
		Count(&count).Error
	return count > 0, err
}

func (r *classRepository) ListEnrollmentsByClass(ctx context.Context, classID uint) ([]entities.Enrollment, error) {
	var enrollments []entities.Enrollment
	err := r.db.WithContext(ctx).
		Preload("Student").
		Preload("Classroom").
		Where("class_id = ?", classID).
		Order("created_at ASC").
		Find(&enrollments).Error
	return enrollments, err
}

func (r *classRepository) ListDirectoryByTeacher(ctx context.Context, teacherID uuid.UUID) ([]entities.Enrollment, error) {
	var enrollments []entities.Enrollment
	err := r.db.WithContext(ctx).
		Preload("Student").
		Preload("Classroom").
		Joins("JOIN classrooms ON classrooms.id = enrollments.class_id AND classrooms.deleted_at IS NULL").
		Where("classrooms.teacher_id = ?", teacherID).
		Order("enrollments.created_at DESC").
		Find(&enrollments).Error
	return enrollments, err
}
