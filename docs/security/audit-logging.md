# Audit Logging and Monitoring (Requirement 2)

## What is logged

| Category | Examples                                                                                                                                                                                   |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `auth`   | Sign-up, sign-in success/failure, MFA challenge and verification, lockout, logout, token refresh and reuse, password change/reset, email verification, MFA enable/disable, backup code use |
| `authz`  | Every RBAC denial and admin-MFA gate denial                                                                                                                                                |
| `data`   | All state-changing API calls (POST/PUT/PATCH/DELETE) and sensitive reads (rosters, attendance exports, audit views) with method, route, status                                             |
| `admin`  | Role requests and decisions, unlock, disable/enable, access reviews, alert acknowledgements, backups and restore tests                                                                     |
| `system` | Startup and shutdown, configuration fingerprint changes, recovered panics, backup failures, audit-chain verification results                                                               |

Each entry records UTC time (microseconds), actor id and email, client IP
(trusted proxy aware), user agent, category, action, outcome
(`success`/`failure`/`denied`), resource and structured details. Passwords,
tokens, codes and secrets are never logged.

## Integrity and confidentiality

- **Append-only**: SQLite triggers (`audit_logs_no_update`,
  `audit_logs_no_delete`) reject updates and deletes, including from the
  application itself.
- **Tamper evidence**: entries form an HMAC-SHA256 hash chain —
  `hash = HMAC(key, prevHash | time | actor | ip | ua | category | action | outcome | resource | encryptedDetails)`.
  **Admin → Audit trail → Verify integrity** (and the overview tile) recompute
  the chain and report the first broken entry; a break raises a critical
  `audit_tamper` alert.
- **Encryption**: the details field is AES-256-GCM encrypted with a key derived
  from `DATA_ENCRYPTION_KEY`, and decrypted only for authorized admin views.
- **Access**: only admins with MFA can read audit data; reads are themselves
  audited.

## Centralization (SIEM)

Every entry is also appended as one JSON object per line to
`AUDIT_LOG_FILE` (default `./logs/audit.jsonl`). Ship this file with any agent
(Filebeat, Fluent Bit, Vector, the Splunk/Elastic/Sentinel forwarders). The
fields are stable and include the chain hash so the SIEM copy can be
cross-checked against the database.

## Alerting

The alert engine (`internal/application/services/alert_engine.go`) evaluates
each event. Alerts are stored, shown under **Admin → Alerts**, de-duplicated for
15 minutes per type and subject, and emailed to `SECURITY_ALERT_EMAIL`.
Critical alerts are also logged with an `ESCALATE` marker for paging
integrations.

| Alert type                             | Trigger                                                    | Severity      |
| -------------------------------------- | ---------------------------------------------------------- | ------------- |
| `multiple_failed_logins`               | ≥5 failed sign-ins for one email in 10 min                 | high          |
| `credential_stuffing`                  | ≥10 failed sign-ins from one IP in 10 min                  | high          |
| `account_lockout`                      | Lockout threshold reached                                  | high          |
| `unusual_access`                       | ≥10 authorization denials for one user in 5 min            | medium        |
| `token_reuse`                          | Rotated refresh token replayed; family revoked             | critical      |
| `privilege_escalation` / `role_change` | Role change approved (to admin / other)                    | high / medium |
| `mfa_disabled`, `access_revoked`       | MFA turned off / account disabled                          | medium        |
| `config_change`                        | Security configuration fingerprint differs from last start | high          |
| `backup_failure`, `service_failure`    | Backup or restore-test failure, recovered panic            | high          |
| `audit_tamper`                         | Hash chain verification failed                             | critical      |

## Retention

Audit records are kept for `AUDIT_RETENTION_DAYS` (default 365 days) in the
database and for the retention period of the SIEM. Because the table is
append-only, purging old records is an administrative operation performed by
the DBA during a change window: export, verify the chain, archive the export to
WORM storage, then remove rows with the triggers temporarily dropped under
two-person control. See [data-protection.md](data-protection.md#retention).
