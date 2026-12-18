# Compliance and Governance (Requirement 8)

## Policies

| Policy                                                                 | Owner            | Review                             |
| ---------------------------------------------------------------------- | ---------------- | ---------------------------------- |
| Information Security Policy (this folder)                              | Security Lead    | Annually                           |
| Access Control Policy ([access-control.md](access-control.md))         | Security Lead    | Annually + quarterly access review |
| Acceptable Use Policy                                                  | IT / Department  | Annually                           |
| Data Protection & Retention ([data-protection.md](data-protection.md)) | DPO              | Annually                           |
| Incident Response ([incident-response.md](incident-response.md))       | Security Lead    | Annually + after incidents         |
| Backup & DR ([backup-and-recovery.md](backup-and-recovery.md))         | Engineering Lead | Annually + after drills            |
| Secure Development ([secure-development.md](secure-development.md))    | Engineering Lead | Annually                           |

## Regulatory alignment

| Framework                    | Relevant controls in Attender                                                                                                            |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| GDPR (where applicable)      | Data minimization, encryption, access control, audit trail, breach notification within 72 h, retention limits, anonymized test data      |
| FERPA (US education records) | Role-scoped access to attendance records, audit of access, disclosure only to authorized staff                                           |
| ISO/IEC 27001 Annex A        | A.5.15 access control, A.5.17 authentication, A.8.15 logging, A.8.13 backup, A.5.24–28 incident management, A.8.25–29 secure development |
| OWASP ASVS L2                | V2 authentication, V3 sessions, V4 access control, V5 validation, V7 logging, V9 communications, V14 configuration                       |

## Risk register

| ID  | Risk                                         | Likelihood | Impact | Treatment                                                                           | Owner       | Status                      |
| --- | -------------------------------------------- | ---------- | ------ | ----------------------------------------------------------------------------------- | ----------- | --------------------------- |
| R1  | Credential stuffing against student accounts | High       | Medium | Lockout, rate limits, breached-password checks, MFA, alerts                         | Security    | Mitigated                   |
| R2  | Admin account takeover                       | Low        | High   | Mandatory MFA, no classroom data access, separation of duties, alerts on escalation | Security    | Mitigated                   |
| R3  | Token theft via XSS                          | Low        | High   | HttpOnly cookies, nonce CSP, React escaping, short access tokens, reuse detection   | Engineering | Mitigated                   |
| R4  | Data loss (host failure, ransomware)         | Medium     | High   | Encrypted 3-2-1 backups, read-only/offsite copies, restore tests, DR plan           | Engineering | Mitigated                   |
| R5  | Insider tampering with logs                  | Low        | High   | Append-only triggers, HMAC chain, SIEM copy                                         | Security    | Mitigated                   |
| R6  | Single SQLite instance limits availability   | Medium     | Medium | RTO 4 h restore; plan migration to managed DB with replicas                         | Engineering | Accepted (review quarterly) |
| R7  | HIBP lookup unavailable                      | Medium     | Low    | Local common-password list still applies; fails open                                | Security    | Accepted                    |
| R8  | Vulnerable dependencies                      | Medium     | Medium | Dependabot, govulncheck, pnpm audit, CodeQL in CI                                   | Engineering | Mitigated                   |

Review the register quarterly with the access review and after every incident.

## Change management

1. Changes are proposed in a pull request with description, risk, rollback plan
   and linked ticket.
2. CI (tests, SAST, dependency and DAST scans) must pass; security-sensitive
   areas need security review.
3. Production configuration changes (env vars, keys, TLS) follow the same
   approval and are recorded; the API's startup fingerprint raises a
   `config_change` alert that the on-call engineer reconciles against the
   approved change.
4. Emergency changes may be applied first by the IC during an incident and must
   be reviewed retroactively within 2 business days.

## Audits and metrics

Track and report quarterly: open alerts and time to acknowledge, access review
completion, MFA adoption (all admins must be 100%), backup success and restore
test results, vulnerability remediation times, training completion. An
internal audit of these controls runs annually.
