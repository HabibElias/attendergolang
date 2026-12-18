package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AccountSecurity holds per-account authentication state embedded in User.
type AccountSecurity struct {
	EmailVerifiedAt     *time.Time `json:"emailVerifiedAt,omitempty"`
	FailedLoginCount    int        `json:"-" gorm:"not null;default:0"`
	LockedUntil         *time.Time `json:"lockedUntil,omitempty"`
	Disabled            bool       `json:"disabled" gorm:"not null;default:false"`
	MFAEnabled          bool       `json:"mfaEnabled" gorm:"column:mfa_enabled;not null;default:false"`
	MFASecretEnc        string     `json:"-" gorm:"column:mfa_secret_enc;type:text;default:''"`
	MFAPendingSecretEnc string     `json:"-" gorm:"column:mfa_pending_secret_enc;type:text;default:''"`
	MFALastStep         int64      `json:"-" gorm:"column:mfa_last_step;not null;default:0"`
	PasswordChangedAt   *time.Time `json:"passwordChangedAt,omitempty"`
	LastLoginAt         *time.Time `json:"lastLoginAt,omitempty"`
	LastLoginIP         string     `json:"-" gorm:"type:text;default:''"`
}

// IsLocked reports whether a temporary brute-force lockout is in effect.
func (a AccountSecurity) IsLocked(now time.Time) bool {
	return a.LockedUntil != nil && a.LockedUntil.After(now)
}

// SessionMeta tracks rotation families and timeouts for refresh sessions.
type SessionMeta struct {
	FamilyID          uuid.UUID `json:"familyId" gorm:"type:text;index"`
	AbsoluteExpiresAt time.Time `json:"absoluteExpiresAt"`
	LastUsedAt        time.Time `json:"lastUsedAt"`
	IP                string    `json:"ip" gorm:"type:text;default:''"`
	UserAgent         string    `json:"userAgent" gorm:"type:text;default:''"`
	RevokedReason     string    `json:"revokedReason,omitempty" gorm:"type:text;default:''"`
}

// Verification token purposes.
const (
	TokenPurposeEmailVerify   = "email_verify"
	TokenPurposePasswordReset = "password_reset"
)

// VerificationToken is a single-use, hashed token sent by email.
type VerificationToken struct {
	ID        uuid.UUID `gorm:"type:text;primaryKey"`
	UserID    uuid.UUID `gorm:"type:text;index;not null"`
	Purpose   string    `gorm:"type:text;index;not null"`
	TokenHash string    `gorm:"type:text;uniqueIndex;not null"`
	ExpiresAt time.Time `gorm:"not null"`
	UsedAt    *time.Time
	CreatedAt time.Time
}

func (t *VerificationToken) BeforeCreate(_ *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

// MFABackupCode is a hashed one-time recovery code.
type MFABackupCode struct {
	ID        uuid.UUID `gorm:"type:text;primaryKey"`
	UserID    uuid.UUID `gorm:"type:text;index;not null"`
	CodeHash  string    `gorm:"type:text;not null"`
	UsedAt    *time.Time
	CreatedAt time.Time
}

func (c *MFABackupCode) BeforeCreate(_ *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
