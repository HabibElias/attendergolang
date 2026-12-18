package services

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/google/uuid"
)

const backupCodeCount = 10

var totpPattern = regexp.MustCompile(`^\d{6}$`)

// verifyFactor accepts a TOTP code (with replay protection) or a backup code.
func (s *AuthService) verifyFactor(ctx context.Context, user *entities.User, code string) (string, bool) {
	code = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(code), " ", ""))
	if totpPattern.MatchString(code) {
		secret, err := s.Cipher.DecryptString(user.MFASecretEnc)
		if err != nil || secret == "" {
			return "", false
		}
		step, ok := security.VerifyTOTP(secret, code, time.Now(), user.MFALastStep)
		if ok {
			_ = s.Users.UpdateFields(ctx, user.ID, map[string]interface{}{"mfa_last_step": step})
		}
		return "totp", ok
	}
	if len(code) == 8 {
		code = code[:4] + "-" + code[4:]
	}
	used, err := s.Security.ConsumeBackupCode(ctx, user.ID, s.Cipher.MAC([]byte(code)))
	if err != nil || !used {
		return "", false
	}
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "mfa.backup_code_used", Outcome: OutcomeOK, ActorID: user.ID, ActorEmail: user.Email})
	return "backup_code", true
}

// BeginMFASetup creates a pending TOTP secret and returns its QR enrollment data.
func (s *AuthService) BeginMFASetup(ctx context.Context, userID uuid.UUID) (*dto.MFASetupResponse, error) {
	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.MFAEnabled {
		return nil, domain_errors.ErrConflict
	}
	secret, err := security.NewTOTPSecret()
	if err != nil {
		return nil, err
	}
	enc, err := s.Cipher.EncryptString(secret)
	if err != nil {
		return nil, err
	}
	if err := s.Users.UpdateFields(ctx, userID, map[string]interface{}{"mfa_pending_secret_enc": enc}); err != nil {
		return nil, err
	}
	uri := security.TOTPURI("Attender", user.Email, secret)
	qr, err := security.QRDataURL(uri)
	if err != nil {
		return nil, err
	}
	return &dto.MFASetupResponse{Secret: secret, OTPAuthURI: uri, QRDataURL: qr}, nil
}

// ConfirmMFASetup verifies the first code, enables MFA, and returns backup codes once.
func (s *AuthService) ConfirmMFASetup(ctx context.Context, userID uuid.UUID, req dto.MFACodeRequest) (*dto.BackupCodesResponse, error) {
	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	secret, err := s.Cipher.DecryptString(user.MFAPendingSecretEnc)
	if err != nil || secret == "" {
		return nil, domain_errors.ErrConflict
	}
	step, ok := security.VerifyTOTP(secret, req.Code, time.Now(), 0)
	if !ok {
		return nil, domain_errors.ErrInvalidMFACode
	}
	if err := s.Users.UpdateFields(ctx, userID, map[string]interface{}{
		"mfa_enabled": true, "mfa_secret_enc": user.MFAPendingSecretEnc, "mfa_pending_secret_enc": "", "mfa_last_step": step,
	}); err != nil {
		return nil, err
	}
	codes, err := s.replaceBackupCodes(ctx, userID)
	if err != nil {
		return nil, err
	}
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "mfa.enabled", Outcome: OutcomeOK, ActorID: userID, ActorEmail: user.Email})
	_ = s.Mailer.Send(security.Mail{To: user.Email, Subject: "Two-factor authentication enabled", Body: "Authenticator-app verification is now required when you sign in to Attender."})
	return &dto.BackupCodesResponse{Codes: codes}, nil
}

func (s *AuthService) replaceBackupCodes(ctx context.Context, userID uuid.UUID) ([]string, error) {
	codes := make([]string, 0, backupCodeCount)
	hashes := make([]string, 0, backupCodeCount)
	for i := 0; i < backupCodeCount; i++ {
		c, err := security.NewBackupCode()
		if err != nil {
			return nil, err
		}
		codes, hashes = append(codes, c), append(hashes, s.Cipher.MAC([]byte(c)))
	}
	return codes, s.Security.ReplaceBackupCodes(ctx, userID, hashes)
}

// RegenerateBackupCodes invalidates old codes after verifying a current factor.
func (s *AuthService) RegenerateBackupCodes(ctx context.Context, userID uuid.UUID, req dto.MFACodeRequest) (*dto.BackupCodesResponse, error) {
	user, err := s.Users.GetByID(ctx, userID)
	if err != nil || !user.MFAEnabled {
		return nil, domain_errors.ErrConflict
	}
	if _, ok := s.verifyFactor(ctx, user, req.Code); !ok {
		return nil, domain_errors.ErrInvalidMFACode
	}
	codes, err := s.replaceBackupCodes(ctx, userID)
	if err != nil {
		return nil, err
	}
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "mfa.backup_codes_regenerated", Outcome: OutcomeOK, ActorID: userID, ActorEmail: user.Email})
	return &dto.BackupCodesResponse{Codes: codes}, nil
}

// DisableMFA requires both the password and a valid second factor.
func (s *AuthService) DisableMFA(ctx context.Context, userID uuid.UUID, req dto.MFADisableRequest) (*dto.MessageResponse, error) {
	user, err := s.Users.GetByID(ctx, userID)
	if err != nil || !user.MFAEnabled {
		return nil, domain_errors.ErrConflict
	}
	if !s.Hasher.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, domain_errors.ErrInvalidCredentials
	}
	if _, ok := s.verifyFactor(ctx, user, req.Code); !ok {
		return nil, domain_errors.ErrInvalidMFACode
	}
	if err := s.Users.UpdateFields(ctx, userID, map[string]interface{}{"mfa_enabled": false, "mfa_secret_enc": "", "mfa_last_step": 0}); err != nil {
		return nil, err
	}
	_ = s.Security.DeleteBackupCodes(ctx, userID)
	_ = s.Sessions.RevokeOthers(ctx, userID, s.currentFamily(ctx), "mfa_disabled")
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "mfa.disabled", Outcome: OutcomeOK, ActorID: userID, ActorEmail: user.Email})
	return &dto.MessageResponse{Message: "Two-factor authentication disabled."}, nil
}

// SecurityStatus summarizes the caller's account protections.
func (s *AuthService) SecurityStatus(ctx context.Context, userID uuid.UUID) (*dto.SecurityStatus, error) {
	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	remaining, _ := s.Security.CountBackupCodes(ctx, userID)
	return &dto.SecurityStatus{EmailVerified: user.EmailVerifiedAt != nil, MFAEnabled: user.MFAEnabled,
		MFARequired: s.mfaSetupRequired(user) || (user.MFAEnabled && user.Role == "admin"), BackupCodesRemaining: remaining,
		PasswordChangedAt: user.PasswordChangedAt, LastLoginAt: user.LastLoginAt, PasswordMinLength: s.Policy.MinLength}, nil
}
