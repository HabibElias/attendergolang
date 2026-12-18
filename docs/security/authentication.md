# Authentication and Sessions (Requirements 1.2–1.5)

## Registration

- **CAPTCHA**: sign-up and forgot-password require a Cloudflare Turnstile token,
  verified server-side (`internal/infrastructure/security/captcha.go`). Local
  development uses Cloudflare's always-pass test keys; production refuses to
  boot with them.
- **Email verification**: new accounts start unverified and cannot sign in
  (`403 EMAIL_NOT_VERIFIED`). A single-use, 24-hour token is emailed; only its
  hash is stored. The verify page requires an explicit click (POST) so mail
  scanners that prefetch links cannot consume the token.
- **No account enumeration**: signing up with an existing email returns the same
  response as a new sign-up; the existing owner receives a notice email instead.
  Forgot-password and resend-verification always return the same message.
- **Rate limits**: sign-up, resend and forgot-password allow 5 requests per IP
  per 15 minutes.
- Personal data never travels in URLs: the "check your email" screen reads the
  address from `sessionStorage`, not a query string.

## Passwords

| Control           | Implementation                                                                                                                                                                                             |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Length            | 12–128 characters (`PASSWORD_MIN_LENGTH`)                                                                                                                                                                  |
| Complexity        | Upper, lower, digit and symbol; no character repeated 4+ times in a row                                                                                                                                    |
| Context           | Must not contain the user's name or email local part                                                                                                                                                       |
| Breached / common | Embedded list of common passwords; optional Have I Been Pwned k-anonymity range check (`PASSWORD_BREACH_CHECK=hibp`, only a 5-character SHA-1 prefix leaves the server; fails open if the service is down) |
| Storage           | bcrypt with per-password salt; cost via `SECURITY_COMPLEXITY` (production minimum 12)                                                                                                                      |
| Timing            | Unknown emails are compared against a dummy hash so response time does not reveal whether an account exists                                                                                                |
| Lockout           | 5 failed attempts (`LOCKOUT_THRESHOLD`) lock the account for 15 minutes (`LOCKOUT_MINUTES`) and raise an alert; admins can unlock early                                                                    |
| Throttling        | Login and MFA verification: 10 requests per IP per minute; windowed alerts for ≥5 failures per email or ≥10 per IP in 10 minutes                                                                           |
| Change / reset    | Changing a password signs out all other sessions; resetting signs out all sessions and requires the MFA code when MFA is on; the owner is notified by email                                                |
| Reset tokens      | Single-use, hashed at rest, valid 30 minutes                                                                                                                                                               |

The frontend mirrors the rules (`src/lib/contracts/password-policy.ts`) and
shows a live strength checklist; the API remains the authority.

## Sessions and tokens

- **Access token**: HS256 JWT, 15 minutes (`SECURITY_ACCESS_EXPIRIES=900`), with
  issuer, unique `jti` and the server-side session id (`sid`).
- **Refresh token**: 7 days, stored only as a hash, **rotated on every use**.
  Rotation keeps a 30-second grace window for parallel requests; replaying a
  rotated token after that revokes the whole token family and raises a
  critical `token_reuse` alert (likely theft).
- **Server-side validation on every request**: the session behind `sid` must be
  active; idle timeout 30 minutes (`SESSION_IDLE_MINUTES`) and absolute timeout
  12 hours (`SESSION_ABSOLUTE_HOURS`) are enforced by the API, not the client.
- **Revocation**: logout revokes the current session family; "sign out
  everywhere" revokes all; users can end individual sessions from Account →
  Security. Password changes, role changes and account disablement revoke
  sessions automatically. Revoked sessions invalidate their access tokens
  immediately.
- **Storage in the browser**: tokens live in `HttpOnly`, `Secure` (production),
  `SameSite=Lax` cookies set by the Next.js server; browser JavaScript never sees
  them. The interim MFA challenge token uses a separate `SameSite=Strict`,
  5-minute cookie.
- **CSRF**: Server Actions are POST-only with Next.js origin checks; custom
  route handlers that change state call `assertSameOrigin`
  (`src/server/http/same-origin.ts`), which rejects cross-site `Origin` and
  `Sec-Fetch-Site` values. The API itself accepts only bearer tokens, never
  cookies, so it cannot be driven cross-site.
- **Transport**: the API serves TLS (optionally mutual TLS) directly or behind a
  TLS-terminating proxy; HSTS is sent by both tiers.

## Multi-factor authentication

- **Factor**: TOTP (RFC 6238, SHA-1, 6 digits, 30-second step, ±1 step skew)
  compatible with Google Authenticator, Microsoft Authenticator, 1Password, etc.
- **Enrollment** (Account → Security): the server generates a secret, shows a QR
  code and the manual key, and enables MFA only after a valid code is entered.
  Secrets are encrypted with AES-256-GCM at rest.
- **Replay protection**: each accepted time step is remembered; the same code
  cannot be used twice.
- **Backup codes**: 10 single-use codes (`xxxx-xxxx`), stored as keyed hashes,
  shown once with copy/download; can be regenerated (requires a current code).
- **Sign-in flow**: after a correct password, users with MFA receive a 5-minute
  challenge instead of a session; the session is issued only after a valid TOTP
  or backup code. Failures count toward lockout.
- **Policy**: admins must enroll before any admin API responds
  (`ADMIN_REQUIRE_MFA=true`); they are redirected to enrollment after sign-in.
  Disabling MFA needs the password plus a code, and raises an alert.
