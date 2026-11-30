package repositories

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/google/uuid"
)

type ExcuseRequestRepository interface {
	Create(ctx context.Context, req *entities.ExcuseRequest) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.ExcuseRequest, error)
	Update(ctx context.Context, req *entities.ExcuseRequest) error
	ListByTeacherID(ctx context.Context, teacherID uuid.UUID) ([]entities.ExcuseRequest, error)
	ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entities.ExcuseRequest, error)
}
