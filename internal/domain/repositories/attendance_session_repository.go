package repositories

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/google/uuid"
)

type AttendanceSessionRepository interface {
	Create(ctx context.Context, session *entities.AttendanceSession) error
	GetByID(ctx context.Context, id uint) (*entities.AttendanceSession, error)
	GetActiveByClassID(ctx context.Context, classID uint) (*entities.AttendanceSession, error)
	GetActiveByCode(ctx context.Context, code string) (*entities.AttendanceSession, error)
	Update(ctx context.Context, session *entities.AttendanceSession) error
	ListByTeacherID(ctx context.Context, teacherID uuid.UUID) ([]entities.AttendanceSession, error)
	ListByClassID(ctx context.Context, classID uint) ([]entities.AttendanceSession, error)
	FindByClassAndDate(ctx context.Context, classID uint, sessionDate string) (*entities.AttendanceSession, error)
}
