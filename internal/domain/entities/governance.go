package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Role change request statuses.
const (
	RoleRequestPending  = "pending"
	RoleRequestApproved = "approved"
	RoleRequestRejected = "rejected"
)

// RoleChangeRequest records a requested privilege change and its approval.
type RoleChangeRequest struct {
	ID           uuid.UUID  `json:"id" gorm:"type:text;primaryKey"`
	TargetUserID uuid.UUID  `json:"targetUserId" gorm:"type:text;index;not null"`
	RequestedBy  uuid.UUID  `json:"requestedBy" gorm:"type:text;index;not null"`
	FromRole     string     `json:"fromRole" gorm:"type:text"`
	ToRole       string     `json:"toRole" gorm:"type:text;not null"`
	Reason       string     `json:"reason" gorm:"type:text;not null"`
	Status       string     `json:"status" gorm:"type:text;index;not null"`
	ReviewedBy   *uuid.UUID `json:"reviewedBy,omitempty" gorm:"type:text"`
	ReviewNote   string     `json:"reviewNote" gorm:"type:text;default:''"`
	ReviewedAt   *time.Time `json:"reviewedAt,omitempty"`
	Target       *User      `json:"target,omitempty" gorm:"foreignKey:TargetUserID"`
	Requester    *User      `json:"requester,omitempty" gorm:"foreignKey:RequestedBy"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

func (r *RoleChangeRequest) BeforeCreate(_ *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

// AccessReview records a periodic review of role assignments.
type AccessReview struct {
	ID           uuid.UUID `json:"id" gorm:"type:text;primaryKey"`
	ReviewerID   uuid.UUID `json:"reviewerId" gorm:"type:text;index;not null"`
	Notes        string    `json:"notes" gorm:"type:text"`
	StaleCount   int       `json:"staleCount"`
	RevokedCount int       `json:"revokedCount"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (r *AccessReview) BeforeCreate(_ *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

// AuditLog is an append-only, hash-chained record of security-relevant events.
// Details are AES-GCM encrypted; Hash = HMAC(prevHash || canonical fields).
type AuditLog struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	OccurredAt time.Time `json:"occurredAt" gorm:"index;not null"`
	ActorID    string    `json:"actorId" gorm:"type:text;index"`
	ActorEmail string    `json:"actorEmail" gorm:"type:text;index"`
	IP         string    `json:"ip" gorm:"type:text"`
	UserAgent  string    `json:"userAgent" gorm:"type:text"`
	Category   string    `json:"category" gorm:"type:text;index;not null"`
	Action     string    `json:"action" gorm:"type:text;index;not null"`
	Outcome    string    `json:"outcome" gorm:"type:text;not null"`
	Resource   string    `json:"resource" gorm:"type:text"`
	DetailsEnc string    `json:"-" gorm:"type:text"`
	PrevHash   string    `json:"prevHash" gorm:"type:text;not null"`
	Hash       string    `json:"hash" gorm:"type:text;uniqueIndex;not null"`
}

// Alert statuses and severities.
const (
	AlertOpen         = "open"
	AlertAcknowledged = "acknowledged"
	SeverityCritical  = "critical"
	SeverityHigh      = "high"
	SeverityMedium    = "medium"
)

// SecurityAlert is raised by the alert engine and routed to the security team.
type SecurityAlert struct {
	ID        uuid.UUID  `json:"id" gorm:"type:text;primaryKey"`
	Type      string     `json:"type" gorm:"type:text;index;not null"`
	Severity  string     `json:"severity" gorm:"type:text;not null"`
	Message   string     `json:"message" gorm:"type:text;not null"`
	Subject   string     `json:"subject" gorm:"type:text;index"`
	Status    string     `json:"status" gorm:"type:text;index;not null"`
	RoutedTo  string     `json:"routedTo" gorm:"type:text"`
	AckBy     *uuid.UUID `json:"ackBy,omitempty" gorm:"type:text"`
	AckAt     *time.Time `json:"ackAt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

func (a *SecurityAlert) BeforeCreate(_ *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

// SystemState stores small key/value facts such as the last config fingerprint.
type SystemState struct {
	Key       string `gorm:"type:text;primaryKey"`
	Value     string `gorm:"type:text"`
	UpdatedAt time.Time
}
