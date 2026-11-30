package services

import (
	"context"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/google/uuid"
)

func (s *ClassService) DiscoverClasses(ctx context.Context, viewerID uuid.UUID, query string) ([]dto.DiscoverClassDTO, error) {
	items, err := s.classRepo.SearchAvailable(ctx, query, 40)
	if err != nil {
		return nil, err
	}

	enrolledMap := make(map[uint]bool)
	if enrolled, err := s.classRepo.ListByStudentID(ctx, viewerID); err == nil {
		for _, c := range enrolled {
			enrolledMap[c.ID] = true
		}
	}

	reqStatusMap := make(map[uint]string)
	if reqs, err := s.joinReqRepo.ListByStudentID(ctx, viewerID); err == nil {
		for _, r := range reqs {
			reqStatusMap[r.ClassID] = r.Status
		}
	}

	out := make([]dto.DiscoverClassDTO, 0, len(items))
	for i := range items {
		base := toClassResponse(&items[i])
		joinStatus := "none"
		if enrolledMap[items[i].ID] {
			joinStatus = "enrolled"
		} else if st, ok := reqStatusMap[items[i].ID]; ok {
			joinStatus = st
		}
		out = append(out, dto.DiscoverClassDTO{
			ID:            base.ID,
			Code:          base.Code,
			Name:          base.Name,
			Room:          base.Room,
			Instructor:    base.Instructor,
			EnrolledCount: base.EnrolledCount,
			Schedules:     base.Schedules,
			JoinStatus:    joinStatus,
		})
	}
	return out, nil
}

func (s *ClassService) RequestJoinClass(ctx context.Context, studentID uuid.UUID, input dto.CreateJoinRequestInput) (*dto.JoinRequestResponse, error) {
	classroom, err := s.classRepo.GetByID(ctx, input.ClassID)
	if err != nil {
		return nil, err
	}
	enrolled, err := s.classRepo.IsStudentEnrolled(ctx, classroom.ID, studentID)
	if err != nil {
		return nil, err
	}
	if enrolled {
		return nil, domain_errors.ErrConflict
	}

	req := &entities.CourseJoinRequest{
		ClassID:   classroom.ID,
		StudentID: studentID,
		Note:      strings.TrimSpace(input.Note),
		Status:    valueobjects.ExcuseStatusPending,
	}
	if err := s.joinReqRepo.CreateOrReopen(ctx, req); err != nil {
		return nil, err
	}
	reloaded, err := s.joinReqRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return toJoinRequestResponse(reloaded), nil
}

func (s *ClassService) ListJoinRequests(ctx context.Context, userID uuid.UUID, role string) ([]dto.JoinRequestResponse, error) {
	var (
		items []entities.CourseJoinRequest
		err   error
	)
	if role == valueobjects.RoleTeacher {
		items, err = s.joinReqRepo.ListByTeacherID(ctx, userID)
	} else {
		items, err = s.joinReqRepo.ListByStudentID(ctx, userID)
	}
	if err != nil {
		return nil, err
	}

	out := make([]dto.JoinRequestResponse, 0, len(items))
	for i := range items {
		out = append(out, *toJoinRequestResponse(&items[i]))
	}
	return out, nil
}

func (s *ClassService) ReviewJoinRequest(
	ctx context.Context,
	teacherID uuid.UUID,
	requestID uuid.UUID,
	decision string,
) (*dto.JoinRequestResponse, error) {
	req, err := s.joinReqRepo.GetByID(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if req.Classroom == nil || req.Classroom.TeacherID != teacherID {
		return nil, domain_errors.ErrForbidden
	}

	now := time.Now()
	req.Status = decision
	req.ReviewedBy = &teacherID
	req.ReviewedAt = &now
	if err := s.joinReqRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	if decision == valueobjects.ExcuseStatusApproved && req.Student != nil {
		if err := s.classRepo.UpsertEnrollment(ctx, &entities.Enrollment{
			ClassID:     req.ClassID,
			StudentID:   req.StudentID,
			StudentCode: req.Student.Code,
		}); err != nil {
			return nil, err
		}
	}
	return toJoinRequestResponse(req), nil
}

func toJoinRequestResponse(r *entities.CourseJoinRequest) *dto.JoinRequestResponse {
	code, name, room, instructor := "", "", "", "Faculty"
	if r.Classroom != nil {
		code = r.Classroom.Code
		name = r.Classroom.Name
		room = r.Classroom.Room
		instructor = resolveInstructorName(r.Classroom)
	}
	studentName, studentCode, studentEmail := "Student", "", ""
	if r.Student != nil {
		studentName = r.Student.FullName
		studentCode = r.Student.Code
		studentEmail = r.Student.Email
	}
	return &dto.JoinRequestResponse{
		ID:           r.ID,
		ClassID:      r.ClassID,
		CourseCode:   code,
		CourseName:   name,
		Instructor:   instructor,
		Room:         room,
		StudentID:    r.StudentID,
		StudentName:  studentName,
		StudentCode:  studentCode,
		StudentEmail: studentEmail,
		Note:         r.Note,
		Status:       r.Status,
		CreatedAt:    r.CreatedAt,
	}
}
