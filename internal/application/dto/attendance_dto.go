package dto

import (
	"time"

	"github.com/google/uuid"
)

type CheckInRequest struct {
	Code           string `json:"code" validate:"required,min=6,max=8"`
	Channel        string `json:"channel" validate:"omitempty,oneof=qr code"`
	DistanceMeters int    `json:"distanceMeters" validate:"omitempty,min=0,max=10000"`
}

type OverrideStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=present late absent excused"`
}

type RosterItemResponse struct {
	RecordID    string     `json:"recordId"`
	StudentID   uuid.UUID  `json:"studentId"`
	StudentCode string     `json:"studentCode"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Status      string     `json:"status"`
	Channel     string     `json:"channel,omitempty"`
	CheckedInAt *time.Time `json:"checkedInAt,omitempty"`
}

type CheckInReceiptResponse struct {
	ID          uuid.UUID `json:"id"`
	SessionID   uint      `json:"sessionId"`
	ClassName   string    `json:"className"`
	Room        string    `json:"room"`
	Status      string    `json:"status"`
	Channel     string    `json:"channel"`
	CodeUsed    string    `json:"codeUsed"`
	CheckedInAt time.Time `json:"checkedInAt"`
}
