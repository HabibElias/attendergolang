# Access Control (Requirement 1.1)

## Roles and least privilege

| Role      | Purpose                                 | Classroom APIs                           | Admin APIs     | MFA                                     |
| --------- | --------------------------------------- | ---------------------------------------- | -------------- | --------------------------------------- |
| `student` | Join classes, check in, request excuses | Own enrollments, sessions, attendance    | None           | Optional                                |
| `teacher` | Run classes and sessions                | Own classes, rosters, sessions, QR codes | None           | Optional (recommended)                  |
| `admin`   | Security administration                 | **None** (separation of duties)          | All `/admin/*` | **Required** before any admin API works |

Permissions are declared per role as `METHOD /path` patterns in
`internal/config/permission.go`. `RoleAuthMiddleware` denies anything not listed
(default deny) and records every denial in the audit log (`authz.denied`); ten
denials by one user in five minutes raise an `unusual_access` alert. The live matrix is
visible to admins under **Admin → Roles & approvals**.

Admins deliberately hold no classroom permissions, so a compromised admin
account cannot read or alter attendance records, and a teacher cannot grant
themselves security powers.

## Role change workflow (approval + separation of duties)

1. A user requests a role from **Account → Security → Role change**, or an admin
   proposes a change for another user from **Admin → Users**. A business reason
   (10–500 characters) is mandatory. Only one pending request per user exists.
2. The request is stored as `pending` in `role_change_requests` and audit-logged.
3. A **different** administrator reviews it. The API rejects (403
   `SEPARATION_OF_DUTIES`) a review by the requester or by the subject of the
   request — nobody can approve their own elevation.
4. On approval the role changes, **all of the target's sessions are revoked** so
   the new privileges take effect at next sign-in, and an alert is raised
   (`role_change`; `privilege_escalation` at high severity when the new role
   is `admin`).
5. Rejections are recorded with the reviewer's note.

## Periodic access review (quarterly)

**Admin → Access review** lists privileged accounts (teachers and admins) with
no sign-in for 90 days, pending requests, the last review date and the next due
date (90 days after the last review). The overview flags reviews as _Overdue_.

Procedure, run each quarter by a security administrator:

1. Export or view the stale-account list; confirm with department heads whether
   each account is still needed.
2. Select accounts to revoke; they are disabled and all their sessions revoked.
3. Record notes (scope, findings, decisions). The review, the reviewer and the
   revoked IDs are stored in `access_reviews` and in the audit trail.
4. Check open role requests and the role matrix for drift from this document.

## Account administration

Admins can unlock accounts locked by brute-force protection and disable or
re-enable accounts (a reason is required; admins cannot disable themselves).
Disabling revokes every session immediately. All actions are audit-logged.
