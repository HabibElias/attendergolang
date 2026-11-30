package repositories

import (
	"context"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/google/uuid"
)

type JoinRequestRepository interface {
	CreateOrReopen(ctx context.Context, req *entities.CourseJoinRequest) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.CourseJoinRequest, error)
	GetByClassAndStudent(ctx context.Context, classID uint, studentID uuid.UUID) (*entities.CourseJoinRequest, error)
	ListByTeacherID(ctx context.Context, teacherID uuid.UUID) ([]entities.CourseJoinRequest, error)
	ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entities.CourseJoinRequest, error)
	Update(ctx context.Context, req *entities.CourseJoinRequest) error
}
