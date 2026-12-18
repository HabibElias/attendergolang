package dto

import (
	"time"

	"github.com/google/uuid"
)

type RoleChangeRequestInput struct {
	TargetUserID *uuid.UUID `json:"targetUserId"`
	ToRole       string     `json:"toRole" validate:"required,oneof=student teacher admin"`
	Reason       string     `json:"reason" validate:"required,min=10,max=500"`
}

type RoleReviewInput struct {
	Decision string `json:"decision" validate:"required,oneof=approve reject"`
	Note     string `json:"note" validate:"max=500"`
}

type RoleRequestDTO struct {
	ID          uuid.UUID  `json:"id"`
	TargetID    uuid.UUID  `json:"targetUserId"`
	TargetEmail string     `json:"targetEmail"`
	TargetName  string     `json:"targetName"`
	RequestedBy string     `json:"requestedBy"`
	FromRole    string     `json:"fromRole"`
	ToRole      string     `json:"toRole"`
	Reason      string     `json:"reason"`
	Status      string     `json:"status"`
	ReviewNote  string     `json:"reviewNote"`
	ReviewedAt  *time.Time `json:"reviewedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type AdminUserDTO struct {
	ID            uuid.UUID  `json:"id"`
	Email         string     `json:"email"`
	FullName      string     `json:"fullName"`
	Role          string     `json:"role"`
	Disabled      bool       `json:"disabled"`
	Locked        bool       `json:"locked"`
	MFAEnabled    bool       `json:"mfaEnabled"`
	EmailVerified bool       `json:"emailVerified"`
	LastLoginAt   *time.Time `json:"lastLoginAt,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type DisableUserInput struct {
	Disabled bool   `json:"disabled"`
	Reason   string `json:"reason" validate:"required,min=5,max=300"`
}

type AccessReviewReport struct {
	StaleUsers      []AdminUserDTO `json:"staleUsers"`
	StaleAfterDays  int            `json:"staleAfterDays"`
	PendingRequests int            `json:"pendingRequests"`
	LastReviewAt    *time.Time     `json:"lastReviewAt,omitempty"`
	NextReviewDue   time.Time      `json:"nextReviewDue"`
	Overdue         bool           `json:"overdue"`
}

type AccessReviewInput struct {
	Notes         string      `json:"notes" validate:"required,min=5,max=2000"`
	RevokeUserIDs []uuid.UUID `json:"revokeUserIds" validate:"max=200"`
}

type RoleMatrixEntry struct {
	Role        string   `json:"role"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}
