package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID                 uuid.UUID      `json:"id" gorm:"type:text;primaryKey"`
	Email              string         `json:"email" gorm:"type:text;uniqueIndex;not null"`
	PasswordHash       string         `json:"-" gorm:"type:text;not null"`
	FullName           string         `json:"fullName" gorm:"type:text;not null"`
	Role               string         `json:"role" gorm:"type:text;default:''"`
	Department         string         `json:"department" gorm:"type:text;default:''"`
	Code               string         `json:"code" gorm:"type:text;index"`
	PhotoURL           string         `json:"photoUrl,omitempty" gorm:"type:text;default:''"`
	ProfileComplete    bool           `json:"profileComplete" gorm:"default:false"`
	OnboardingGoal     string         `json:"onboardingGoal,omitempty" gorm:"type:text;default:''"`
	WorkflowPreference string         `json:"workflowPreference,omitempty" gorm:"type:text;default:''"`
	CreatedAt          time.Time      `json:"createdAt"`
	UpdatedAt          time.Time      `json:"updatedAt"`
	DeletedAt          gorm.DeletedAt `json:"-" gorm:"index"`
}

func (u *User) BeforeCreate(_ *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type Session struct {
	ID               uuid.UUID  `json:"id" gorm:"type:text;primaryKey"`
	UserID           uuid.UUID  `json:"userId" gorm:"type:text;index;not null"`
	RefreshTokenHash string     `json:"-" gorm:"type:text;not null"`
	Active           bool       `json:"active" gorm:"default:true"`
	ExpiresAt        time.Time  `json:"expiresAt"`
	TerminatedAt     *time.Time `json:"terminatedAt,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

func (s *Session) BeforeCreate(_ *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}
