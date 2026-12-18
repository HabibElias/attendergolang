package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
)

// SystemEvents records startup, shutdown, and security configuration drift.
type SystemEvents struct {
	gov   repositories.GovernanceRepository
	audit *AuditService
}

func NewSystemEvents(gov repositories.GovernanceRepository, audit *AuditService) *SystemEvents {
	return &SystemEvents{gov: gov, audit: audit}
}

// securitySettings lists config values whose change must be reviewed.
// Secrets are represented by a hash so they never reach the audit log.
func securitySettings(cfg *config.Config) map[string]string {
	h := cfg.Hardening
	secretHash := sha256.Sum256([]byte(cfg.Security.Secret))
	return map[string]string{
		"env": h.Env, "accessTTL": itoa(cfg.Security.AccessExpiries), "refreshTTL": itoa(cfg.Security.RefreshExpiries),
		"bcryptCost": itoa(cfg.Security.Complexity), "passwordMin": itoa(h.PasswordMinLength), "breachCheck": h.BreachCheck,
		"lockoutThreshold": itoa(h.LockoutThreshold), "lockoutMinutes": itoa(h.LockoutMinutes),
		"idleMinutes": itoa(h.IdleTimeoutMinutes), "absoluteHours": itoa(h.AbsoluteHours),
		"adminRequireMFA": boolStr(h.AdminRequireMFA), "captcha": h.CaptchaProvider, "corsOrigins": cfg.App.FrontendURL,
		"jwtSecretHash": hex.EncodeToString(secretHash[:8]), "tls": boolStr(h.TLSCertFile != ""), "mtls": boolStr(h.TLSClientCAFile != ""),
	}
}

// RecordStartup logs system.startup and system.config_changed when settings drift.
func (e *SystemEvents) RecordStartup(ctx context.Context, cfg *config.Config) {
	current := securitySettings(cfg)
	raw, _ := json.Marshal(current)
	prevRaw, _ := e.gov.GetState(ctx, "security_config")
	if prevRaw != "" && prevRaw != string(raw) {
		var prev map[string]string
		_ = json.Unmarshal([]byte(prevRaw), &prev)
		e.audit.Record(ctx, AuditEvent{Category: CatSystem, Action: "system.config_changed", Outcome: OutcomeOK,
			Details: map[string]interface{}{"changed": diffKeys(prev, current)}})
	}
	_ = e.gov.SetState(ctx, "security_config", string(raw))
	e.audit.Record(ctx, AuditEvent{Category: CatSystem, Action: "system.startup", Outcome: OutcomeOK,
		Details: map[string]interface{}{"service": cfg.App.Service, "env": cfg.Hardening.Env}})
}

func (e *SystemEvents) RecordShutdown(ctx context.Context) {
	e.audit.Record(ctx, AuditEvent{Category: CatSystem, Action: "system.shutdown", Outcome: OutcomeOK})
}

func diffKeys(prev, cur map[string]string) []string {
	var keys []string
	for k, v := range cur {
		if prev[k] != v {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
