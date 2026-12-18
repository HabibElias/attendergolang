# API Inventory

Base path: `/api/v1`. "Rate" is per client IP unless marked per user.
Roles: **S** student, **T** teacher, **A** admin (MFA enrolled). Every
authenticated route validates the JWT _and_ the server-side session (idle and
absolute timeouts), applies a 300/min per-user limit and is audit-logged when
it changes state. Review this list whenever `router.go` or `permission.go`
changes.

## Public

| Method | Path                        | Purpose                                        | Rate       |
| ------ | --------------------------- | ---------------------------------------------- | ---------- |
| GET    | `/health`                   | Liveness                                       | —          |
| POST   | `/auth/signup`              | Register (CAPTCHA, policy, verification email) | 5 / 15 min |
| POST   | `/auth/login`               | Password sign-in; may return MFA challenge     | 10 / min   |
| POST   | `/auth/mfa/verify`          | Complete MFA challenge                         | 10 / min   |
| POST   | `/auth/refresh`             | Rotate refresh token                           | 60 / min   |
| POST   | `/auth/verify-email`        | Confirm email token                            | 10 / min   |
| POST   | `/auth/verify-email/resend` | Resend verification (generic reply)            | 5 / 15 min |
| POST   | `/auth/password/forgot`     | Send reset link (CAPTCHA, generic reply)       | 5 / 15 min |
| POST   | `/auth/password/reset`      | Reset with token (+MFA code if enabled)        | 10 / min   |

## Any signed-in user

| Method    | Path                                                            | Purpose                                    |
| --------- | --------------------------------------------------------------- | ------------------------------------------ |
| POST      | `/auth/logout`                                                  | Revoke current session family              |
| POST      | `/auth/logout-all`                                              | Revoke all sessions                        |
| GET, PUT  | `/profile`                                                      | Read / update own profile                  |
| POST      | `/profile/onboarding`                                           | Complete onboarding                        |
| GET       | `/classes/discover`                                             | Browse joinable classes                    |
| POST      | `/classes/students/lookup`                                      | Look up students by email                  |
| GET       | `/account/security`                                             | Security status                            |
| PUT       | `/account/password`                                             | Change password (signs out other sessions) |
| POST      | `/account/mfa/setup` · `/enable` · `/backup-codes` · `/disable` | MFA lifecycle                              |
| GET       | `/account/sessions`                                             | List own sessions                          |
| DELETE    | `/account/sessions/:id`                                         | Revoke one own session                     |
| GET, POST | `/account/role-requests`                                        | Own role requests / request a role change  |

## Classroom (role-checked, default deny)

| Method            | Path                                                                 | S   | T   |
| ----------------- | -------------------------------------------------------------------- | --- | --- |
| GET               | `/dashboard`, `/calendar`                                            | ✓   | ✓   |
| GET               | `/classes`, `/classes/:id`                                           | ✓   | ✓   |
| POST, PUT, DELETE | `/classes`, `/classes/:id`                                           |     | ✓   |
| POST              | `/classes/join`                                                      | ✓   |     |
| GET               | `/classes/join-requests`                                             | ✓   | ✓   |
| POST              | `/classes/join-requests`                                             | ✓   |     |
| PATCH             | `/classes/join-requests/:id/review`                                  |     | ✓   |
| GET, POST         | `/classes/students`, POST `/classes/students/bulk`                   |     | ✓   |
| GET               | `/sessions`, `/sessions/:id`                                         | ✓   | ✓   |
| POST              | `/sessions`, `/sessions/:classId/rotate`, `/sessions/:classId/close` |     | ✓   |
| POST              | `/attendance/checkin`                                                | ✓   |     |
| GET               | `/attendance/receipts`                                               | ✓   |     |
| GET, PATCH        | `/attendance/sessions/:sessionId/roster[/:studentId]`                |     | ✓   |
| GET               | `/requests`                                                          | ✓   | ✓   |
| POST              | `/requests`                                                          | ✓   |     |
| PATCH             | `/requests/:id/review`                                               |     | ✓   |

Ownership (a teacher's own classes, a student's own enrollments) is enforced in
the services in addition to the role check.

## Admin (role `admin` + MFA enrolled)

| Method    | Path                              | Purpose                                                           |
| --------- | --------------------------------- | ----------------------------------------------------------------- |
| GET       | `/admin/overview`                 | Alerts, approvals, review status, backups, audit integrity        |
| GET       | `/admin/users`                    | Search users (`q`, `role`)                                        |
| POST      | `/admin/users/:id/unlock`         | Clear lockout                                                     |
| PATCH     | `/admin/users/:id/status`         | Disable / enable (reason required)                                |
| GET       | `/admin/roles`                    | Role permission matrix                                            |
| GET       | `/admin/role-requests`            | Role requests (`status`)                                          |
| PATCH     | `/admin/role-requests/:id/review` | Approve / reject (not own or self-targeted)                       |
| GET, POST | `/admin/access-review`            | Quarterly review report / record review                           |
| GET       | `/admin/audit-logs`               | Audit entries (`category`, `outcome`, `actor`, `before`, `limit`) |
| GET       | `/admin/audit-logs/verify`        | Verify hash chain                                                 |
| GET       | `/admin/alerts`                   | Alerts (`status`)                                                 |
| PATCH     | `/admin/alerts/:id/ack`           | Acknowledge                                                       |
| GET, POST | `/admin/backups`                  | List / create encrypted backup                                    |
| POST      | `/admin/backups/:name/verify`     | Isolated restore test                                             |

## Next.js route handlers (frontend, same origin)

| Method | Path                              | Protection                                      |
| ------ | --------------------------------- | ----------------------------------------------- |
| GET    | `/api/health`                     | Public                                          |
| GET    | `/api/v1/classes/discover`        | Session cookie                                  |
| POST   | `/api/v1/classes/students/lookup` | Session cookie + same-origin check, 32 KB limit |
| GET    | `/api/v1/sessions/:id/live`       | Session cookie                                  |
