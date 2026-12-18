package dto

import (
	"time"

	"github.com/google/uuid"
)

type SignupRequest struct {
	FullName     string `json:"fullName" validate:"required,min=2,max=120"`
	Email        string `json:"email" validate:"required,email,max=160"`
	Password     string `json:"password" validate:"required,min=12,max=128"`
	CaptchaToken string `json:"captchaToken" validate:"max=4096"`
}

type SignupResponse struct {
	VerificationRequired bool   `json:"verificationRequired"`
	Email                string `json:"email"`
	Message              string `json:"message"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=160"`
	Password string `json:"password" validate:"required,min=1,max=128"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" validate:"required,max=4096"`
}

type AuthUserDTO struct {
	ID              uuid.UUID `json:"id"`
	Email           string    `json:"email"`
	FullName        string    `json:"fullName"`
	Role            string    `json:"role"`
	Department      string    `json:"department"`
	Code            string    `json:"code"`
	PhotoURL        string    `json:"photoUrl,omitempty"`
	ProfileComplete bool      `json:"profileComplete"`
	MFAEnabled      bool      `json:"mfaEnabled"`
}

// AuthResponse carries tokens, or an MFA challenge when a second factor is due.
type AuthResponse struct {
	AccessToken      string       `json:"accessToken,omitempty"`
	RefreshToken     string       `json:"refreshToken,omitempty"`
	User             *AuthUserDTO `json:"user,omitempty"`
	MFARequired      bool         `json:"mfaRequired,omitempty"`
	MFAToken         string       `json:"mfaToken,omitempty"`
	MFASetupRequired bool         `json:"mfaSetupRequired,omitempty"`
}

type MFAVerifyRequest struct {
	MFAToken string `json:"mfaToken" validate:"required,max=4096"`
	Code     string `json:"code" validate:"required,min=6,max=16"`
}

type TokenRequest struct {
	Token string `json:"token" validate:"required,min=16,max=256"`
}

type EmailRequest struct {
	Email        string `json:"email" validate:"required,email,max=160"`
	CaptchaToken string `json:"captchaToken" validate:"max=4096"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" validate:"required,min=16,max=256"`
	Password string `json:"password" validate:"required,min=12,max=128"`
	MFACode  string `json:"mfaCode" validate:"max=16"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" validate:"required,max=128"`
	NewPassword     string `json:"newPassword" validate:"required,min=12,max=128"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type SessionDTO struct {
	ID        uuid.UUID `json:"id"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"userAgent"`
	CreatedAt time.Time `json:"createdAt"`
	LastUsed  time.Time `json:"lastUsedAt"`
	ExpiresAt time.Time `json:"expiresAt"`
	Current   bool      `json:"current"`
}

type MFASetupResponse struct {
	Secret     string `json:"secret"`
	OTPAuthURI string `json:"otpauthUri"`
	QRDataURL  string `json:"qrDataUrl"`
}

type MFACodeRequest struct {
	Code string `json:"code" validate:"required,min=6,max=16"`
}

type MFADisableRequest struct {
	Password string `json:"password" validate:"required,max=128"`
	Code     string `json:"code" validate:"required,min=6,max=16"`
}

type BackupCodesResponse struct {
	Codes []string `json:"codes"`
}

type SecurityStatus struct {
	EmailVerified        bool       `json:"emailVerified"`
	MFAEnabled           bool       `json:"mfaEnabled"`
	MFARequired          bool       `json:"mfaRequired"`
	BackupCodesRemaining int64      `json:"backupCodesRemaining"`
	PasswordChangedAt    *time.Time `json:"passwordChangedAt,omitempty"`
	LastLoginAt          *time.Time `json:"lastLoginAt,omitempty"`
	PasswordMinLength    int        `json:"passwordMinLength"`
}
