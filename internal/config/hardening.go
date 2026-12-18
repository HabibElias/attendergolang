package config

import (
	"crypto/sha256"
	"log"
	"strings"
)

// Turnstile's published always-pass test keys, used as local dev stand-ins.
const (
	TurnstileTestSecret = "1x0000000000000000000000000000000AA"
	devSecretDefault    = "dev-attender-local-secret-change-in-production-32-chars-minimum"
)

// Hardening groups the security controls added for the Project One specification.
type Hardening struct {
	Env                string
	DataKey            []byte
	PasswordMinLength  int
	BreachCheck        string // "local" (embedded list) or "hibp" (k-anonymity range API)
	LockoutThreshold   int
	LockoutMinutes     int
	IdleTimeoutMinutes int
	AbsoluteHours      int
	MFATokenSeconds    int
	AdminRequireMFA    bool
	CaptchaProvider    string // "turnstile" or "none"
	CaptchaSecret      string
	MailProvider       string // "log" (dev outbox) for now
	MailOutboxFile     string
	AlertEmail         string
	AuditFile          string
	AuditRetentionDays int
	BackupDir          string
	BackupOffsiteDir   string
	BackupKeep         int
	BackupIntervalHrs  int
	TLSCertFile        string
	TLSKeyFile         string
	TLSClientCAFile    string
}

func loadHardening(secret string) Hardening {
	h := Hardening{
		Env:                strings.ToLower(getEnvString("APP_ENV", "development")),
		PasswordMinLength:  getEnvInt("PASSWORD_MIN_LENGTH", 12),
		BreachCheck:        getEnvString("PASSWORD_BREACH_CHECK", "local"),
		LockoutThreshold:   getEnvInt("LOCKOUT_THRESHOLD", 5),
		LockoutMinutes:     getEnvInt("LOCKOUT_MINUTES", 15),
		IdleTimeoutMinutes: getEnvInt("SESSION_IDLE_MINUTES", 30),
		AbsoluteHours:      getEnvInt("SESSION_ABSOLUTE_HOURS", 12),
		MFATokenSeconds:    getEnvInt("MFA_CHALLENGE_SECONDS", 300),
		AdminRequireMFA:    getEnvString("ADMIN_REQUIRE_MFA", "true") == "true",
		CaptchaProvider:    getEnvString("CAPTCHA_PROVIDER", "turnstile"),
		CaptchaSecret:      getEnvString("CAPTCHA_SECRET", TurnstileTestSecret),
		MailProvider:       getEnvString("MAIL_PROVIDER", "log"),
		MailOutboxFile:     getEnvString("MAIL_OUTBOX_FILE", "./logs/dev-outbox.jsonl"),
		AlertEmail:         getEnvString("SECURITY_ALERT_EMAIL", "security-team@attender.local"),
		AuditFile:          getEnvString("AUDIT_LOG_FILE", "./logs/audit.jsonl"),
		AuditRetentionDays: getEnvInt("AUDIT_RETENTION_DAYS", 365),
		BackupDir:          getEnvString("BACKUP_DIR", "./backups/primary"),
		BackupOffsiteDir:   getEnvString("BACKUP_OFFSITE_DIR", "./backups/offsite"),
		BackupKeep:         getEnvInt("BACKUP_KEEP", 14),
		BackupIntervalHrs:  getEnvInt("BACKUP_INTERVAL_HOURS", 24),
		TLSCertFile:        getEnvString("TLS_CERT_FILE", ""),
		TLSKeyFile:         getEnvString("TLS_KEY_FILE", ""),
		TLSClientCAFile:    getEnvString("TLS_CLIENT_CA_FILE", ""),
	}
	h.DataKey = deriveDataKey(getEnvString("DATA_ENCRYPTION_KEY", ""), secret)
	enforceProductionDefaults(h, secret)
	return h
}

// deriveDataKey returns a 32-byte AES-256 key. An explicit key is preferred;
// in development it falls back to a label-separated hash of the JWT secret.
func deriveDataKey(explicit, secret string) []byte {
	source := explicit
	if source == "" {
		source = "attender-data-key:" + secret
	}
	sum := sha256.Sum256([]byte(source))
	return sum[:]
}

// enforceProductionDefaults refuses to boot production with insecure defaults.
func enforceProductionDefaults(h Hardening, secret string) {
	if h.Env != "production" {
		return
	}
	if secret == devSecretDefault {
		log.Fatal("FATAL: SECURITY_SECRET still uses the development default")
	}
	if getEnvString("DATA_ENCRYPTION_KEY", "") == "" {
		log.Fatal("FATAL: DATA_ENCRYPTION_KEY is required in production")
	}
	if h.CaptchaProvider == "turnstile" && h.CaptchaSecret == TurnstileTestSecret {
		log.Fatal("FATAL: CAPTCHA_SECRET still uses the Turnstile test key")
	}
	if getEnvInt("SECURITY_COMPLEXITY", 10) < 12 {
		log.Fatal("FATAL: SECURITY_COMPLEXITY (bcrypt cost) must be at least 12 in production")
	}
	if h.TLSCertFile == "" && getEnvString("TLS_TERMINATED_UPSTREAM", "") != "true" {
		log.Fatal("FATAL: configure TLS_CERT_FILE/TLS_KEY_FILE or set TLS_TERMINATED_UPSTREAM=true behind a TLS proxy")
	}
}

// IsProduction reports whether the API runs with production hardening.
func (h Hardening) IsProduction() bool { return h.Env == "production" }

// DefaultHardening is used by tests and tools that build Config by hand.
func DefaultHardening(secret string) Hardening {
	return Hardening{
		Env:                "test",
		DataKey:            deriveDataKey("", secret),
		PasswordMinLength:  12,
		BreachCheck:        "local",
		LockoutThreshold:   5,
		LockoutMinutes:     15,
		IdleTimeoutMinutes: 30,
		AbsoluteHours:      12,
		MFATokenSeconds:    300,
		AdminRequireMFA:    true,
		CaptchaProvider:    "none",
		MailProvider:       "log",
		AlertEmail:         "security-team@attender.local",
		AuditRetentionDays: 365,
		BackupKeep:         3,
	}
}
