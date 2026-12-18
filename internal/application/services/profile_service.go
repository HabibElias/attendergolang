package services

import (
	"context"
	"errors"
	"github.com/HabibElias/attendergolang/internal/application/reqctx"
	"strings"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/google/uuid"
)

type ProfileService struct {
	userRepo  repositories.UserRepository
	classRepo repositories.ClassRepository
	classSvc  *ClassService
	tokens    TokenIssuer
}

func NewProfileService(
	userRepo repositories.UserRepository,
	classRepo repositories.ClassRepository,
	classSvc *ClassService,
	tokens TokenIssuer,
) *ProfileService {
	return &ProfileService{
		userRepo:  userRepo,
		classRepo: classRepo,
		classSvc:  classSvc,
		tokens:    tokens,
	}
}

func (s *ProfileService) GetProfile(ctx context.Context, userID uuid.UUID) (*dto.ProfileResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toProfileResponse(user, ""), nil
}

func (s *ProfileService) SetupOnboarding(ctx context.Context, userID uuid.UUID, req dto.SetupProfileRequest) (*dto.ProfileResponse, error) {
	if !valueobjects.IsValidRole(req.Role) {
		return nil, domain_errors.ErrInvalidInput
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.ProfileComplete && user.Role != "" {
		return nil, domain_errors.ErrRoleAlreadyLocked
	}

	if user.Code == "" {
		code, err := utils.GenerateInstitutionCode(req.Role)
		if err != nil {
			return nil, err
		}
		user.Code = code
	}

	user.Role = req.Role
	user.ProfileComplete = true
	user.OnboardingGoal = strings.TrimSpace(req.Goal)
	user.WorkflowPreference = strings.TrimSpace(req.Preference)
	if dept := strings.TrimSpace(req.Department); dept != "" {
		user.Department = dept
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	s.seedStarterCourse(ctx, user, req)

	accessToken, err := s.tokens.GenerateAccessToken(user.ID, user.Role, reqctx.Resolve(ctx).SessionID)
	if err != nil {
		return nil, err
	}
	return toProfileResponse(user, accessToken), nil
}

func (s *ProfileService) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	nextEmail := strings.ToLower(strings.TrimSpace(req.Email))
	if nextEmail != user.Email {
		existing, err := s.userRepo.GetByEmail(ctx, nextEmail)
		if err == nil && existing.ID != user.ID {
			return nil, domain_errors.ErrUserAlreadyExists
		}
		if err != nil && !errors.Is(err, domain_errors.ErrUserNotFound) {
			return nil, err
		}
	}

	user.FullName = strings.TrimSpace(req.FullName)
	user.Email = nextEmail
	user.Department = strings.TrimSpace(req.Department)

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	return toProfileResponse(user, ""), nil
}

func (s *ProfileService) seedStarterCourse(ctx context.Context, user *entities.User, req dto.SetupProfileRequest) {
	if user.Role == valueobjects.RoleTeacher {
		s.seedTeacherOnboardingCourse(ctx, user, req)
		return
	}

	if len(req.RequestedClassIDs) > 0 && s.classSvc != nil {
		for _, cid := range req.RequestedClassIDs {
			if cid > 0 {
				_, _ = s.classSvc.RequestJoinClass(ctx, user.ID, dto.CreateJoinRequestInput{
					ClassID: cid,
					Note:    "Requested during student onboarding",
				})
			}
		}
		return
	}

	code := strings.ToUpper(strings.TrimSpace(req.CourseCode))
	if code == "" {
		return
	}
	course, err := s.classRepo.GetByCode(ctx, code)
	if err != nil {
		return
	}
	if s.classSvc != nil {
		_, _ = s.classSvc.RequestJoinClass(ctx, user.ID, dto.CreateJoinRequestInput{
			ClassID: course.ID,
			Note:    "Requested during student onboarding",
		})
	}
}

func (s *ProfileService) seedTeacherOnboardingCourse(ctx context.Context, user *entities.User, req dto.SetupProfileRequest) {
	if req.Course != nil && strings.TrimSpace(req.Course.Name) != "" {
		if s.classSvc != nil {
			_, _ = s.classSvc.CreateClass(ctx, user.ID, dto.CreateClassRequest{
				Code:           req.Course.Code,
				Name:           req.Course.Name,
				Room:           req.Course.Room,
				InstructorName: req.Course.InstructorName,
				Icon:           "book",
				Schedules:      req.Course.Schedules,
				InitialStudent: req.Course.InitialStudent,
				BulkEmails:     req.Course.BulkEmails,
			})
			return
		}
	}

	code := strings.ToUpper(strings.TrimSpace(req.CourseCode))
	name := strings.TrimSpace(req.CourseName)
	if code == "" && name == "" {
		return
	}
	if code == "" {
		code = "CS 101"
	}
	if name == "" {
		name = "Starter Course"
	}
	room := strings.TrimSpace(req.CourseRoom)
	if room == "" {
		room = "Room 204"
	}
	schedules := []dto.ScheduleInput{
		{Day: "Monday", Start: "09:00", End: "10:30"},
		{Day: "Wednesday", Start: "09:00", End: "10:30"},
	}
	if s.classSvc != nil {
		_, _ = s.classSvc.CreateClass(ctx, user.ID, dto.CreateClassRequest{
			Code:           code,
			Name:           name,
			Room:           room,
			InstructorName: user.FullName,
			Icon:           "book",
			Schedules:      schedules,
		})
		return
	}
	course := &entities.Classroom{
		TeacherID:      user.ID,
		Code:           code,
		Name:           name,
		Room:           room,
		InstructorName: user.FullName,
		Icon:           "book",
		Schedules: []entities.ClassSchedule{
			{Day: "Monday", StartTime: "09:00", EndTime: "10:30"},
			{Day: "Wednesday", StartTime: "09:00", EndTime: "10:30"},
		},
	}
	_ = s.classRepo.Create(ctx, course)
}

func toProfileResponse(user *entities.User, accessToken string) *dto.ProfileResponse {
	return &dto.ProfileResponse{
		ID:                 user.ID,
		Email:              user.Email,
		FullName:           user.FullName,
		Role:               user.Role,
		Department:         user.Department,
		Code:               user.Code,
		PhotoURL:           user.PhotoURL,
		ProfileComplete:    user.ProfileComplete,
		OnboardingGoal:     user.OnboardingGoal,
		WorkflowPreference: user.WorkflowPreference,
		AccessToken:        accessToken,
		MFAEnabled:         user.MFAEnabled,
		EmailVerified:      user.EmailVerifiedAt != nil,
	}
}
