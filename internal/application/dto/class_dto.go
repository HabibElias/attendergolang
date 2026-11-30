package dto

import (
	"time"

	"github.com/google/uuid"
)

type ScheduleInput struct {
	Day   string `json:"day" validate:"required,oneof=Monday Tuesday Wednesday Thursday Friday Saturday Sunday"`
	Start string `json:"start" validate:"required,min=4,max=8"`
	End   string `json:"end" validate:"required,min=4,max=8"`
}

type InitialStudentInput struct {
	Email string `json:"email" validate:"required,email,max=160"`
}

type CreateClassRequest struct {
	Code           string               `json:"code" validate:"omitempty,max=24"`
	Name           string               `json:"name" validate:"required,min=1,max=100"`
	Room           string               `json:"room" validate:"omitempty,max=40"`
	InstructorName string               `json:"instructorName" validate:"omitempty,max=80"`
	Icon           string               `json:"icon" validate:"omitempty,max=50"`
	Schedules      []ScheduleInput      `json:"schedules" validate:"required,min=1,dive"`
	InitialStudent *InitialStudentInput `json:"initialStudent,omitempty" validate:"omitempty"`
	BulkEmails     []string             `json:"bulkEmails,omitempty" validate:"omitempty,dive,email"`
}

type UpdateClassRequest struct {
	Code           string          `json:"code" validate:"omitempty,max=24"`
	Name           string          `json:"name" validate:"required,min=1,max=100"`
	Room           string          `json:"room" validate:"omitempty,max=40"`
	InstructorName string          `json:"instructorName" validate:"omitempty,max=80"`
	Icon           string          `json:"icon" validate:"omitempty,max=50"`
	Schedules      []ScheduleInput `json:"schedules" validate:"required,min=1,dive"`
}

type JoinClassRequest struct {
	CourseCode string `json:"courseCode" validate:"required,min=2,max=24"`
}

type CreateJoinRequestInput struct {
	ClassID uint   `json:"classId" validate:"required,gt=0"`
	Note    string `json:"note" validate:"omitempty,max=240"`
}

type ReviewJoinRequestInput struct {
	Decision string `json:"decision" validate:"required,oneof=approved rejected"`
}

type EnrollSingleStudentRequest struct {
	Email       string   `json:"email" validate:"required,email,max=160"`
	CourseCodes []string `json:"courseCodes" validate:"omitempty,dive,required"`
	ClassIDs    []uint   `json:"classIds" validate:"omitempty,dive,gt=0"`
}

type BulkStudentsRequest struct {
	Emails      []string `json:"emails" validate:"required,min=1,dive,email"`
	CourseCodes []string `json:"courseCodes" validate:"omitempty,dive,required"`
	ClassIDs    []uint   `json:"classIds" validate:"omitempty,dive,gt=0"`
}

type LookupStudentsRequest struct {
	Emails []string `json:"emails" validate:"required,min=1,dive,email"`
}

type StudentLookupItem struct {
	Email       string `json:"email"`
	Found       bool   `json:"found"`
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	StudentCode string `json:"studentCode,omitempty"`
}

type ClassScheduleDTO struct {
	ID    uint   `json:"id"`
	Day   string `json:"day"`
	Start string `json:"start"`
	End   string `json:"end"`
}

type ClassResponse struct {
	ID               uint               `json:"id"`
	Code             string             `json:"code"`
	Name             string             `json:"name"`
	Room             string             `json:"room"`
	Icon             string             `json:"icon"`
	Instructor       string             `json:"instructor"`
	EnrolledCount    int                `json:"enrolledCount"`
	AttendanceRate   float64            `json:"attendanceRate"`
	AttendedCount    int                `json:"attendedCount"`
	TotalSessions    int                `json:"totalSessions"`
	LastCheckIn      string             `json:"lastCheckIn"`
	Schedules        []ClassScheduleDTO `json:"schedules"`
	MissingEmails    []string           `json:"missingEmails,omitempty"`
	EnrollmentNotice string             `json:"enrollmentNotice,omitempty"`
}

type DiscoverClassDTO struct {
	ID            uint               `json:"id"`
	Code          string             `json:"code"`
	Name          string             `json:"name"`
	Room          string             `json:"room"`
	Instructor    string             `json:"instructor"`
	EnrolledCount int                `json:"enrolledCount"`
	Schedules     []ClassScheduleDTO `json:"schedules"`
	JoinStatus    string             `json:"joinStatus"`
}

type JoinRequestResponse struct {
	ID           uuid.UUID `json:"id"`
	ClassID      uint      `json:"classId"`
	CourseCode   string    `json:"courseCode"`
	CourseName   string    `json:"courseName"`
	Instructor   string    `json:"instructor"`
	Room         string    `json:"room"`
	StudentID    uuid.UUID `json:"studentId"`
	StudentName  string    `json:"studentName"`
	StudentCode  string    `json:"studentCode"`
	StudentEmail string    `json:"studentEmail"`
	Note         string    `json:"note,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"createdAt"`
}

type DirectoryStudentResponse struct {
	ID             uuid.UUID `json:"id"`
	StudentCode    string    `json:"studentCode"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	CourseCodes    []string  `json:"courseCodes"`
	AttendanceRate float64   `json:"attendanceRate"`
	MissedStreak   int       `json:"missedStreak"`
	LastSeen       string    `json:"lastSeen"`
}

type EnrollmentBatchResult struct {
	AddedCount     int      `json:"addedCount"`
	UpdatedCount   int      `json:"updatedCount"`
	EnrolledEmails []string `json:"enrolledEmails,omitempty"`
	MissingEmails  []string `json:"missingEmails,omitempty"`
}
