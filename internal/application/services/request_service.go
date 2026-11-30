package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/google/uuid"
)

type RequestService struct {
	reqRepo        repositories.ExcuseRequestRepository
	classRepo      repositories.ClassRepository
	sessionRepo    repositories.AttendanceSessionRepository
	attendanceRepo repositories.AttendanceRepository
}

func NewRequestService(
	reqRepo repositories.ExcuseRequestRepository,
	classRepo repositories.ClassRepository,
	sessionRepo repositories.AttendanceSessionRepository,
	attendanceRepo repositories.AttendanceRepository,
) *RequestService {
	return &RequestService{
		reqRepo:        reqRepo,
		classRepo:      classRepo,
		sessionRepo:    sessionRepo,
		attendanceRepo: attendanceRepo,
	}
}

func (s *RequestService) CreateRequest(ctx context.Context, studentID uuid.UUID, req dto.CreateExcuseRequest) (*dto.ExcuseRequestResponse, error) {
	classroom, err := s.classRepo.GetByID(ctx, req.ClassID)
	if err != nil {
		return nil, err
	}
	enrolled, err := s.classRepo.IsStudentEnrolled(ctx, req.ClassID, studentID)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, domain_errors.ErrForbidden
	}

	item := &entities.ExcuseRequest{
		ID:          uuid.New(),
		ClassID:     req.ClassID,
		StudentID:   studentID,
		SessionDate: req.SessionDate,
		Category:    req.Category,
		Reason:      strings.TrimSpace(req.Reason),
		Status:      valueobjects.ExcuseStatusPending,
	}
	if err := s.reqRepo.Create(ctx, item); err != nil {
		return nil, err
	}
	item.Classroom = classroom
	return toExcuseResponse(item), nil
}

func (s *RequestService) ReviewRequest(ctx context.Context, teacherID uuid.UUID, requestID uuid.UUID, req dto.ReviewExcuseRequest) (*dto.ExcuseRequestResponse, error) {
	if !valueobjects.IsValidExcuseDecision(req.Decision) {
		return nil, domain_errors.ErrInvalidInput
	}
	item, err := s.reqRepo.GetByID(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if item.Classroom == nil || item.Classroom.TeacherID != teacherID {
		return nil, domain_errors.ErrForbidden
	}

	now := time.Now()
	item.Status = req.Decision
	item.ReviewedBy = &teacherID
	item.ReviewedAt = &now

	if err := s.reqRepo.Update(ctx, item); err != nil {
		return nil, err
	}

	// Sync attendance record to excused when approved and session exists for that date.
	if req.Decision == valueobjects.ExcuseStatusApproved {
		if sess, err := s.sessionRepo.FindByClassAndDate(ctx, item.ClassID, item.SessionDate); err == nil {
			existing, findErr := s.attendanceRepo.FindBySessionAndStudent(ctx, sess.ID, item.StudentID)
			if errors.Is(findErr, domain_errors.ErrNotFound) {
				_ = s.attendanceRepo.Create(ctx, &entities.AttendanceRecord{
					ID:        uuid.New(),
					SessionID: sess.ID,
					ClassID:   item.ClassID,
					StudentID: item.StudentID,
					Status:    valueobjects.StatusExcused,
					Channel:   valueobjects.ChannelOverride,
				})
			} else if findErr == nil {
				existing.Status = valueobjects.StatusExcused
				existing.Channel = valueobjects.ChannelOverride
				_ = s.attendanceRepo.Update(ctx, existing)
			}
		}
	}

	return toExcuseResponse(item), nil
}

func (s *RequestService) ListRequests(ctx context.Context, userID uuid.UUID, role string) ([]dto.ExcuseRequestResponse, error) {
	var (
		items []entities.ExcuseRequest
		err   error
	)
	if role == valueobjects.RoleTeacher {
		items, err = s.reqRepo.ListByTeacherID(ctx, userID)
	} else {
		items, err = s.reqRepo.ListByStudentID(ctx, userID)
	}
	if err != nil {
		return nil, err
	}

	out := make([]dto.ExcuseRequestResponse, 0, len(items))
	for i := range items {
		out = append(out, *toExcuseResponse(&items[i]))
	}
	return out, nil
}

func toExcuseResponse(e *entities.ExcuseRequest) *dto.ExcuseRequestResponse {
	code, name := "", ""
	if e.Classroom != nil {
		code = e.Classroom.Code
		name = e.Classroom.Name
	}
	studentName, studentCode := "", ""
	if e.Student != nil {
		studentName = e.Student.FullName
		studentCode = e.Student.Code
	}
	return &dto.ExcuseRequestResponse{
		ID:          e.ID,
		ClassID:     e.ClassID,
		CourseCode:  code,
		CourseName:  name,
		StudentID:   e.StudentID,
		StudentName: studentName,
		StudentCode: studentCode,
		SessionDate: e.SessionDate,
		Category:    e.Category,
		Reason:      e.Reason,
		Status:      e.Status,
		CreatedAt:   e.CreatedAt,
	}
}
