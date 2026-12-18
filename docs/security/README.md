# Attender Security Program

This folder documents how Attender (Go API `attendergolang` + Next.js frontend
`attendernextjs`) implements the security requirements in _Project I —
Security Requirements_. Each requirement maps to code (technical controls) or to
a policy/procedure in this folder (administrative controls).

| #   | Requirement area                                         | Where it lives                                                                                                   | Type             |
| --- | -------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------- |
| 1.1 | Role-based access control                                | [access-control.md](access-control.md), `internal/config/permission.go`, `middleware/role.go`                    | Code             |
| 1.2 | Secure registration (verification, CAPTCHA)              | [authentication.md](authentication.md#registration)                                                              | Code             |
| 1.3 | Password policy & storage                                | [authentication.md](authentication.md#passwords)                                                                 | Code             |
| 1.4 | Token-based auth, session management                     | [authentication.md](authentication.md#sessions-and-tokens)                                                       | Code             |
| 1.5 | Multi-factor authentication                              | [authentication.md](authentication.md#multi-factor-authentication)                                               | Code             |
| 2   | Audit logging, integrity, alerting                       | [audit-logging.md](audit-logging.md)                                                                             | Code             |
| 3   | Backups, encryption, restore tests                       | [backup-and-recovery.md](backup-and-recovery.md)                                                                 | Code + procedure |
| 4   | Data protection, input validation, headers, API security | [data-protection.md](data-protection.md), [api-inventory.md](api-inventory.md)                                   | Code             |
| 5   | Secure development & testing                             | [secure-development.md](secure-development.md), `.github/workflows/security.yml`                                 | CI + procedure   |
| 6   | Incident response, BC/DR                                 | [incident-response.md](incident-response.md), [backup-and-recovery.md](backup-and-recovery.md#disaster-recovery) | Procedure        |
| 7   | Security awareness & training                            | [security-awareness-training.md](security-awareness-training.md)                                                 | Policy           |
| 8   | Compliance & governance                                  | [compliance-governance.md](compliance-governance.md)                                                             | Policy           |

## Architecture at a glance

```
Browser ──HTTPS──▶ Next.js (proxy.ts: CSP nonce, security headers)
                     │  HttpOnly SameSite cookies hold access/refresh tokens
                     │  Server Actions + route handlers (same-origin check)
                     ▼
                  Go API (Fiber) ── TLS / optional mTLS
                     │  rate limits → JWT + session validation → RBAC → audit
                     ▼
                  SQLite (GORM) ── append-only audit triggers
                     │
                     ├─▶ logs/audit.jsonl  (SIEM shipping)
                     └─▶ backups/primary + backups/offsite (AES-256-GCM, read-only)
```

Tokens never reach browser JavaScript: the Next.js server stores them in
HttpOnly cookies and forwards them to the API as bearer tokens.

## Configuration that must change for production

The API refuses to start with `APP_ENV=production` while any of these still use
development defaults: `SECURITY_SECRET`, `DATA_ENCRYPTION_KEY`, `CAPTCHA_SECRET`
(Turnstile test key), `SECURITY_COMPLEXITY` < 12, and missing TLS
(`TLS_CERT_FILE`/`TLS_KEY_FILE` or `TLS_TERMINATED_UPSTREAM=true`). Also set
`MAIL_PROVIDER` to a real mailer, `SECURITY_ALERT_EMAIL`, `BACKUP_OFFSITE_DIR`
on a separate volume, and `NEXT_PUBLIC_TURNSTILE_SITE_KEY` on the frontend.
