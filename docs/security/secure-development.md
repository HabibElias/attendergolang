# Secure Development Lifecycle (Requirement 5)

## Practices

- **Design**: threat-model new features that touch authentication, roles,
  personal data or file handling (STRIDE checklist in the pull request).
- **Code standards**: typed DTO/Zod validation at every boundary, parameterized
  queries only, no secrets in code, generic client errors, `server-only` imports
  for server modules, size/complexity limits enforced by lint.
- **Secrets**: `.env` files are git-ignored; production secrets come from the
  deployment's secret store; the API refuses insecure defaults in production.
- **Review**: every change goes through a pull request with at least one
  reviewer; security-sensitive paths (auth, permissions, audit, crypto, backup)
  need a reviewer from the security group.
- **Dependencies**: Dependabot opens weekly update PRs; lockfiles are committed;
  new dependencies need a stated reason and a maintenance/license check.

## Automated testing (CI: `.github/workflows/security.yml`)

| Stage                   | Backend (Go)                                                                                                                                             | Frontend (Next.js)                        |
| ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- |
| Unit / integration      | `go test -race ./...` including security tests (policy, lockout, refresh reuse, MFA, separation of duties, audit tamper, backup restore, path traversal) | `pnpm test` (contracts, CSP, same-origin) |
| Static analysis (SAST)  | `go vet`, `gosec`, CodeQL                                                                                                                                | `tsc`, ESLint, CodeQL                     |
| Dependency scanning     | `govulncheck`                                                                                                                                            | `pnpm audit --prod`                       |
| Dynamic analysis (DAST) | OWASP ZAP baseline scan against the running stack                                                                                                        | (same scan)                               |

Findings at high severity block merging. Accepted risks are recorded in the
risk register ([compliance-governance.md](compliance-governance.md#risk-register))
with an owner and review date.

## Penetration testing and vulnerability management

- External penetration test annually and before major releases, covering the
  OWASP ASVS Level 2 controls documented here.
- Remediation targets: critical 7 days, high 30 days, medium 90 days.
- Vulnerability reports: security@ mailbox; acknowledge within 2 business days.

## Release

Releases are built by CI from tagged commits; the deploy uses the same
artifacts that passed the checks. Configuration changes to security settings
are detected at startup (`config_change` alert) and must match an approved
change record.
