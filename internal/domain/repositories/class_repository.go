package repositories

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/google/uuid"
)

type ClassRepository interface {
	Create(ctx context.Context, classroom *entities.Classroom) error
	GetByID(ctx context.Context, id uint) (*entities.Classroom, error)
	GetByCode(ctx context.Context, code string) (*entities.Classroom, error)
	UpdateWithSchedules(ctx context.Context, classroom *entities.Classroom, schedules []entities.ClassSchedule) error
	Delete(ctx context.Context, id uint) error
	ListByTeacherID(ctx context.Context, teacherID uuid.UUID) ([]entities.Classroom, error)
	ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entities.Classroom, error)
	SearchAvailable(ctx context.Context, query string, limit int) ([]entities.Classroom, error)
	UpsertEnrollment(ctx context.Context, enrollment *entities.Enrollment) error
	IsStudentEnrolled(ctx context.Context, classID uint, studentID uuid.UUID) (bool, error)
	ListEnrollmentsByClass(ctx context.Context, classID uint) ([]entities.Enrollment, error)
	ListDirectoryByTeacher(ctx context.Context, teacherID uuid.UUID) ([]entities.Enrollment, error)
}
