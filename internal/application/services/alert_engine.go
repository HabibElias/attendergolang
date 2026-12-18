package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
)

// AlertEngine turns audit events into deduplicated, routed security alerts.
type AlertEngine struct {
	gov       repositories.GovernanceRepository
	audit     repositories.AuditRepository
	mailer    security.Mailer
	routeTo   string
	threshold int
}

func NewAlertEngine(gov repositories.GovernanceRepository, audit repositories.AuditRepository, mailer security.Mailer, routeTo string, threshold int) *AlertEngine {
	if threshold <= 0 {
		threshold = 5
	}
	return &AlertEngine{gov: gov, audit: audit, mailer: mailer, routeTo: routeTo, threshold: threshold}
}

type alertRule struct {
	typ, severity, subject, message string
}

// directRules fire on a single event.
var directRules = map[string]alertRule{
	"auth.lockout":           {"account_lockout", entities.SeverityHigh, "", "Account locked after repeated failed sign-ins"},
	"auth.refresh_reuse":     {"token_reuse", entities.SeverityCritical, "", "Revoked refresh token was replayed; all sessions revoked"},
	"system.config_changed":  {"config_change", entities.SeverityHigh, "", "Security configuration changed since last start"},
	"system.panic":           {"service_failure", entities.SeverityHigh, "", "Unhandled panic recovered in API"},
	"backup.failed":          {"backup_failure", entities.SeverityHigh, "", "Scheduled backup or restore test failed"},
	"audit.integrity_failed": {"audit_tamper", entities.SeverityCritical, "", "Audit log hash chain verification failed"},
	"mfa.disabled":           {"mfa_disabled", entities.SeverityMedium, "", "Multi-factor authentication was disabled"},
	"admin.user_disabled":    {"access_revoked", entities.SeverityMedium, "", "An account's access was revoked"},
}

func (a *AlertEngine) Evaluate(ctx context.Context, e *entities.AuditLog) {
	if strings.HasPrefix(e.Action, "alert.") {
		return
	}
	subject := e.ActorEmail
	if subject == "" {
		subject = e.IP
	}
	if rule, ok := directRules[e.Action]; ok {
		a.raise(ctx, rule.typ, rule.severity, subject, fmt.Sprintf("%s (%s)", rule.message, describe(e)))
	}
	a.evaluateRoleChange(ctx, e)
	a.evaluateWindows(ctx, e)
}

func (a *AlertEngine) evaluateRoleChange(ctx context.Context, e *entities.AuditLog) {
	if e.Action != "rbac.role_change_approved" {
		return
	}
	sev, typ := entities.SeverityMedium, "role_change"
	if strings.Contains(e.Resource, "->admin") {
		sev, typ = entities.SeverityHigh, "privilege_escalation"
	}
	a.raise(ctx, typ, sev, e.Resource, "Role change approved: "+e.Resource+" by "+e.ActorEmail)
}

// evaluateWindows applies count-over-time thresholds.
func (a *AlertEngine) evaluateWindows(ctx context.Context, e *entities.AuditLog) {
	now := time.Now()
	switch {
	case e.Action == "auth.login" && e.Outcome == "failure":
		if a.count(ctx, "auth.login", "actor_email", e.ActorEmail, now.Add(-10*time.Minute)) >= int64(a.threshold) && e.ActorEmail != "" {
			a.raise(ctx, "multiple_failed_logins", entities.SeverityHigh, e.ActorEmail, "Multiple failed sign-ins for "+e.ActorEmail)
		}
		if e.IP != "" && a.count(ctx, "auth.login", "ip", e.IP, now.Add(-10*time.Minute)) >= int64(a.threshold*2) {
			a.raise(ctx, "credential_stuffing", entities.SeverityHigh, e.IP, "Many failed sign-ins from IP "+e.IP)
		}
	case e.Action == "authz.denied" && e.ActorID != "":
		if a.count(ctx, "authz.denied", "actor_id", e.ActorID, now.Add(-5*time.Minute)) >= 10 {
			a.raise(ctx, "unusual_access", entities.SeverityMedium, e.ActorID, "Repeated access denials for "+describe(e))
		}
	}
}

func (a *AlertEngine) count(ctx context.Context, action, field, value string, since time.Time) int64 {
	if value == "" {
		return 0
	}
	n, err := a.audit.CountSince(ctx, action, field, value, since)
	if err != nil {
		return 0
	}
	return n
}

func (a *AlertEngine) raise(ctx context.Context, typ, severity, subject, message string) {
	if dup, _ := a.gov.RecentAlertExists(ctx, typ, subject, time.Now().Add(-15*time.Minute)); dup {
		return
	}
	alert := &entities.SecurityAlert{Type: typ, Severity: severity, Message: message, Subject: subject,
		Status: entities.AlertOpen, RoutedTo: a.routeTo}
	if err := a.gov.CreateAlert(ctx, alert); err != nil {
		log.Printf("ALERT WRITE FAILED type=%s err=%v", typ, err)
		return
	}
	if severity == entities.SeverityCritical {
		log.Printf("ESCALATE critical alert %s: %s", typ, message)
	}
	_ = a.mailer.Send(security.Mail{To: a.routeTo,
		Subject: fmt.Sprintf("[%s] Attender security alert: %s", strings.ToUpper(severity), typ),
		Body:    message + "\nReview and acknowledge in the admin console: /admin/alerts"})
}

func describe(e *entities.AuditLog) string {
	who := e.ActorEmail
	if who == "" {
		who = "unknown actor"
	}
	if e.IP != "" {
		who += " from " + e.IP
	}
	return who
}
