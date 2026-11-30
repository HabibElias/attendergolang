package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateExcuseRequest struct {
	ClassID     uint   `json:"classId" validate:"required,gt=0"`
	SessionDate string `json:"sessionDate" validate:"required,len=10"`
	Category    string `json:"category" validate:"required,oneof=medical academic personal other"`
	Reason      string `json:"reason" validate:"required,min=10,max=280"`
}

type ReviewExcuseRequest struct {
	Decision string `json:"decision" validate:"required,oneof=approved rejected"`
}

type ExcuseRequestResponse struct {
	ID          uuid.UUID `json:"id"`
	ClassID     uint      `json:"classId"`
	CourseCode  string    `json:"courseCode"`
	CourseName  string    `json:"courseName"`
	StudentID   uuid.UUID `json:"studentId"`
	StudentName string    `json:"studentName"`
	StudentCode string    `json:"studentCode"`
	SessionDate string    `json:"sessionDate"`
	Category    string    `json:"category"`
	Reason      string    `json:"reason"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}
