package repositories

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/google/uuid"
)

type AttendanceRepository interface {
	Create(ctx context.Context, record *entities.AttendanceRecord) error
	Update(ctx context.Context, record *entities.AttendanceRecord) error
	FindBySessionAndStudent(ctx context.Context, sessionID uint, studentID uuid.UUID) (*entities.AttendanceRecord, error)
	ExistsBySessionAndStudent(ctx context.Context, sessionID uint, studentID uuid.UUID) (bool, error)
	ListBySessionID(ctx context.Context, sessionID uint) ([]entities.AttendanceRecord, error)
	ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entities.AttendanceRecord, error)
	ListByClassID(ctx context.Context, classID uint) ([]entities.AttendanceRecord, error)
}
