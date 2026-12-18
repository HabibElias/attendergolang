package repositories

import (
	"context"
	"time"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/google/uuid"
)

// SecurityRepository stores verification tokens and MFA backup codes.
type SecurityRepository interface {
	CreateToken(ctx context.Context, t *entities.VerificationToken) error
	FindUsableToken(ctx context.Context, purpose, hash string, now time.Time) (*entities.VerificationToken, error)
	ConsumeToken(ctx context.Context, id uuid.UUID) error
	InvalidateTokens(ctx context.Context, userID uuid.UUID, purpose string) error
	ReplaceBackupCodes(ctx context.Context, userID uuid.UUID, hashes []string) error
	ConsumeBackupCode(ctx context.Context, userID uuid.UUID, hash string) (bool, error)
	CountBackupCodes(ctx context.Context, userID uuid.UUID) (int64, error)
	DeleteBackupCodes(ctx context.Context, userID uuid.UUID) error
}

// GovernanceRepository stores role workflows, access reviews, and alerts.
type GovernanceRepository interface {
	CreateRoleRequest(ctx context.Context, r *entities.RoleChangeRequest) error
	GetRoleRequest(ctx context.Context, id uuid.UUID) (*entities.RoleChangeRequest, error)
	UpdateRoleRequest(ctx context.Context, r *entities.RoleChangeRequest) error
	ListRoleRequests(ctx context.Context, status string, userID *uuid.UUID) ([]entities.RoleChangeRequest, error)
	HasPendingRoleRequest(ctx context.Context, targetID uuid.UUID) (bool, error)
	CreateAccessReview(ctx context.Context, r *entities.AccessReview) error
	LatestAccessReview(ctx context.Context) (*entities.AccessReview, error)
	CreateAlert(ctx context.Context, a *entities.SecurityAlert) error
	RecentAlertExists(ctx context.Context, alertType, subject string, since time.Time) (bool, error)
	ListAlerts(ctx context.Context, status string, limit int) ([]entities.SecurityAlert, error)
	AckAlert(ctx context.Context, id, by uuid.UUID) error
	GetState(ctx context.Context, key string) (string, error)
	SetState(ctx context.Context, key, value string) error
}

// AuditFilter narrows audit log queries.
type AuditFilter struct {
	Category string
	Actor    string
	Outcome  string
	Limit    int
	BeforeID uint
}

// AuditRepository is append-only by design (no update/delete methods).
type AuditRepository interface {
	Append(ctx context.Context, build func(prevHash string) (*entities.AuditLog, error)) (*entities.AuditLog, error)
	List(ctx context.Context, f AuditFilter) ([]entities.AuditLog, error)
	Walk(ctx context.Context, fn func(entities.AuditLog) error) error
	CountSince(ctx context.Context, action, field, value string, since time.Time) (int64, error)
}
