# Data Protection and API Security (Requirement 4)

## Data classification

| Class            | Examples                                                                                                | Handling                                                                          |
| ---------------- | ------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| **Restricted**   | Password hashes, TOTP secrets, backup-code hashes, refresh-token hashes, encryption keys, audit details | Never displayed or logged; encrypted or hashed at rest; admin-only where viewable |
| **Confidential** | Student names, emails, attendance records, excuse reasons, IP addresses, audit trail                    | Role-scoped access; TLS in transit; encrypted backups; minimum necessary in UI    |
| **Internal**     | Class schedules, course codes, configuration                                                            | Authenticated users only                                                          |
| **Public**       | Landing page, marketing content                                                                         | No restriction                                                                    |

## Encryption

- **In transit**: TLS 1.2+ on the API (`TLS_CERT_FILE`/`TLS_KEY_FILE`) or a
  TLS-terminating proxy; HSTS (2 years, preload) from both tiers. Service-to-
  service mutual TLS is available with `TLS_CLIENT_CA_FILE`, which requires and
  verifies client certificates (e.g. the Next.js server).
- **At rest**: TOTP secrets and audit details use AES-256-GCM; secrets
  (passwords, refresh/verification/reset tokens, backup codes) are hashed;
  backups are AES-256-GCM encrypted. Use full-disk encryption on hosts.

## Retention

| Data                                      | Retention                                                                                                               |
| ----------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| Account and attendance data               | Life of enrollment plus institutional policy (default: 1 academic year after course end), then anonymize                |
| Sessions                                  | Expire after 30 min idle / 12 hours absolute; revoked rows are retained for investigations and purged with account data |
| Verification/reset tokens                 | Expire after 24 h / 30 min; single use                                                                                  |
| Audit trail                               | 365 days online (`AUDIT_RETENTION_DAYS`), longer in SIEM per policy                                                     |
| Backups                                   | 14 daily copies (`BACKUP_KEEP`)                                                                                         |
| Dev mail outbox (`logs/dev-outbox.jsonl`) | Development only; never enabled in production                                                                           |

## Input validation and error handling

- Every request body is validated against typed DTOs (`go-playground/validator`)
  on the API and Zod contracts (`src/lib/contracts/*`) on the frontend; Next.js
  route handlers use strict schemas that reject unknown fields.
- Path and query parameters are parsed into typed values (UUIDs, integers,
  enums); backup names must match `^attender-\d{8}-\d{6}\.db\.enc$`, which
  blocks path traversal.
- GORM uses parameterized queries; no SQL is built from user input.
- React escapes output by default; `dangerouslySetInnerHTML` is used only for
  the static theme script, which carries the CSP nonce.
- Errors returned to clients carry a stable code and generic message; stack
  traces stay in server logs; panics are recovered and logged without exposing
  details. Submitted values and passwords never appear in error responses.

## Security headers

| Header                          | API                                          | Frontend                                                                                                                                                                               |
| ------------------------------- | -------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Content-Security-Policy         | `default-src 'none'; frame-ancestors 'none'` | Nonce-based `script-src 'self' 'nonce-…' 'strict-dynamic'`, `object-src 'none'`, `frame-ancestors 'none'`, `base-uri 'self'`, `form-action 'self'`, Turnstile allowed (`src/proxy.ts`) |
| Strict-Transport-Security       | ✓                                            | ✓                                                                                                                                                                                      |
| X-Content-Type-Options: nosniff | ✓                                            | ✓                                                                                                                                                                                      |
| X-Frame-Options: DENY           | ✓                                            | ✓                                                                                                                                                                                      |
| Referrer-Policy                 | `no-referrer`                                | `strict-origin-when-cross-origin`; token pages `no-referrer`                                                                                                                           |
| Permissions-Policy              | Restrictive                                  | Camera/geolocation self only (QR scan, location check-in)                                                                                                                              |
| Cross-Origin-Opener-Policy      | ✓                                            | ✓                                                                                                                                                                                      |
| Cache-Control                   | `no-store` on API responses                  | Dynamic pages                                                                                                                                                                          |

## API security

- **Authentication** on every non-auth route; **authorization** by explicit
  role permission (default deny).
- **Rate limiting**: sign-in, MFA, email verification and reset 10/min/IP;
  sign-up, resend and forgot-password 5 per 15 min/IP; refresh 60/min/IP;
  authenticated traffic 300/min per user.
- **Size limits**: 1 MB request body on the API; 32 KB JSON bodies on Next.js
  route handlers; read/write timeouts configured on the server.
- **CORS**: only the configured frontend origin.
- **Inventory**: [api-inventory.md](api-inventory.md) lists every endpoint with
  its auth and role requirements; review it when routes change.
