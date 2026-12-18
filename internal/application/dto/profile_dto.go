package dto

import "github.com/google/uuid"

type OnboardingCourseInput struct {
	Code           string               `json:"code" validate:"omitempty,max=24"`
	Name           string               `json:"name" validate:"required,min=1,max=100"`
	Room           string               `json:"room" validate:"omitempty,max=40"`
	InstructorName string               `json:"instructorName" validate:"omitempty,max=80"`
	Schedules      []ScheduleInput      `json:"schedules" validate:"required,min=1,dive"`
	InitialStudent *InitialStudentInput `json:"initialStudent,omitempty" validate:"omitempty"`
	BulkEmails     []string             `json:"bulkEmails,omitempty" validate:"omitempty,dive,email"`
}

type SetupProfileRequest struct {
	Role              string                 `json:"role" validate:"required,oneof=teacher student"`
	Department        string                 `json:"department" validate:"omitempty,max=80"`
	Course            *OnboardingCourseInput `json:"course,omitempty" validate:"omitempty"`
	RequestedClassIDs []uint                 `json:"requestedClassIds,omitempty"`
	Goal              string                 `json:"goal" validate:"omitempty,max=40"`
	Preference        string                 `json:"preference" validate:"omitempty,max=40"`
	CourseName        string                 `json:"courseName" validate:"omitempty,max=100"`
	CourseCode        string                 `json:"courseCode" validate:"omitempty,max=24"`
	CourseRoom        string                 `json:"courseRoom" validate:"omitempty,max=40"`
}

type UpdateProfileRequest struct {
	FullName   string `json:"fullName" validate:"required,min=2,max=80"`
	Email      string `json:"email" validate:"required,email,max=160"`
	Department string `json:"department" validate:"required,min=2,max=80"`
}

type ProfileResponse struct {
	ID                 uuid.UUID `json:"id"`
	Email              string    `json:"email"`
	FullName           string    `json:"fullName"`
	Role               string    `json:"role"`
	Department         string    `json:"department"`
	Code               string    `json:"code"`
	PhotoURL           string    `json:"photoUrl,omitempty"`
	ProfileComplete    bool      `json:"profileComplete"`
	OnboardingGoal     string    `json:"onboardingGoal,omitempty"`
	WorkflowPreference string    `json:"workflowPreference,omitempty"`
	AccessToken        string    `json:"accessToken,omitempty"`
	MFAEnabled         bool      `json:"mfaEnabled"`
	EmailVerified      bool      `json:"emailVerified"`
}
