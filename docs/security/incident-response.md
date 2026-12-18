# Incident Response Plan (Requirement 6)

## Roles

| Role                    | Responsibility                                                            |
| ----------------------- | ------------------------------------------------------------------------- |
| Incident Commander (IC) | Owns the incident, decides severity, coordinates, approves communications |
| Security Lead           | Investigation, containment, evidence handling                             |
| Engineering On-call     | Technical fixes, restores, deployments                                    |
| Communications / DPO    | Notifications to users, institution, regulators                           |
| Scribe                  | Timeline in the incident record                                           |

Keep a current contact sheet (phone and an out-of-band channel) in the
security team's vault. One person may hold several roles in a small team, but
the IC should not also perform hands-on fixes for SEV-1.

## Severity

| Level | Examples                                                                                                                   | Response                                              |
| ----- | -------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| SEV-1 | Confirmed data breach, admin account compromise, `audit_tamper`, ransomware, total outage                                  | Page immediately; IC within 15 min; work continuously |
| SEV-2 | `token_reuse`, `privilege_escalation` not explained by an approved change, credential-stuffing in progress, partial outage | IC within 1 hour                                      |
| SEV-3 | Single account compromise, `multiple_failed_logins`, `unusual_access`, failed backup                                       | Next business day                                     |
| SEV-4 | Policy deviation, informational alerts                                                                                     | Track in backlog                                      |

## Lifecycle

1. **Detect** — sources: Admin → Alerts and alert emails, SIEM correlation on
   `audit.jsonl`, `ESCALATE` log lines, user reports (security@ mailbox),
   dependency/CVE notices from CI.
2. **Triage** — acknowledge the alert, open an incident record, assign IC and
   severity, start the timeline.
3. **Contain** (choose what fits):
   - Disable the affected account (Admin → Users) — revokes all its sessions.
   - Force global sign-out by rotating `SECURITY_SECRET` and restarting.
   - Block offending IPs at the proxy/WAF; tighten rate limits.
   - Rotate `DATA_ENCRYPTION_KEY`-protected secrets if keys may be exposed.
   - Take the service to maintenance mode if data integrity is at risk.
4. **Preserve evidence** — export relevant audit entries and run
   _Verify integrity_; copy `logs/audit.jsonl`, API logs and the latest backup
   to write-once storage; record hashes. Do not modify the live database
   before copying it.
5. **Eradicate** — patch the vulnerability, remove persistence, reset
   credentials and MFA for affected users, review role assignments.
6. **Recover** — restore from backup if needed
   ([backup-and-recovery.md](backup-and-recovery.md#disaster-recovery)),
   verify the audit chain, monitor closely for 14 days.
7. **Notify** — the DPO decides on notifications. Personal-data breaches:
   supervisory authority within 72 hours where GDPR applies; affected students
   and the institution without undue delay; FERPA-covered records per
   institutional policy.
8. **Learn** — blameless post-incident review within 5 business days: timeline,
   root cause, what worked, actions with owners and due dates. Update this plan,
   alert rules and training.

## Playbooks

- **Brute force / credential stuffing**: confirm alert source IPs; block at
  edge; lockouts already protect accounts; check for any successful sign-ins
  from the same IPs; force resets for those accounts.
- **Refresh token reuse**: the family is already revoked; contact the user,
  require password reset and MFA enrollment; look for the same device/IP
  touching other accounts.
- **Unexpected privilege change**: verify the approval record and both admins;
  if unapproved, disable involved accounts, revert the role, treat as SEV-1.
- **Audit chain broken**: SEV-1. Preserve the DB file, compare with the SIEM
  copy to find altered rows, investigate database-level access.
- **Backup failure**: check disk space and permissions on both backup
  directories; run a manual backup and restore test; resolve within 24 hours to
  stay inside the RPO.

## Exercises

Run a tabletop exercise twice a year (rotate scenarios: admin takeover, data
breach, ransomware/restore) and a technical restore drill quarterly.
