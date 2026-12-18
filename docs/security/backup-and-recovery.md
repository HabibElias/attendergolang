# Backup, Recovery and Business Continuity (Requirements 3 and 6)

## Backup design (3-2-1)

| Property     | Implementation                                                                                                                     |
| ------------ | ---------------------------------------------------------------------------------------------------------------------------------- |
| Consistency  | `VACUUM INTO` produces a transactionally consistent SQLite snapshot without stopping the API                                       |
| Encryption   | Snapshot encrypted with AES-256-GCM (key derived from `DATA_ENCRYPTION_KEY`); the plaintext temp file is overwritten and deleted   |
| Three copies | Live database + primary backup (`BACKUP_DIR`) + offsite copy (`BACKUP_OFFSITE_DIR`)                                                |
| Two media    | Mount `BACKUP_OFFSITE_DIR` on a different volume or synced object store (e.g. S3 with Object Lock, Azure immutable blob)           |
| One offsite  | The offsite directory must be replicated outside the host's failure domain                                                         |
| Immutability | Files are written read-only (0400) with a `.sha256` checksum; enable object-lock/WORM retention on the offsite target              |
| Schedule     | Every `BACKUP_INTERVAL_HOURS` (default 24) inside the API, plus on demand from **Admin → Backups** or `go run ./cmd/backup create` |
| Retention    | Newest `BACKUP_KEEP` (default 14) daily backups; older ones are securely deleted (overwritten, then removed)                       |
| Auditing     | Every backup, restore test and failure is audit-logged; failures raise a `backup_failure` alert                                    |

## Restore testing

- **Automated**: after each scheduled backup the API decrypts the newest copy
  into an isolated temporary database, runs `PRAGMA integrity_check` and counts
  users. Failures alert the security team.
- **On demand**: **Admin → Backups → Test restore**, or
  `go run ./cmd/backup verify <name>`.
- **Quarterly drill**: on a staging host, run
  `go run ./cmd/backup restore <name>` (it replaces the configured `DB_PATH`
  and keeps the previous file as `*.pre-restore`), start the API, sign in, and
  record the elapsed time against the RTO below.
- **Test data**: `go run ./cmd/backup anonymize <out.db>` writes a copy of the
  database with personal data replaced, for use outside production.

## Recovery objectives

| Objective       | Target                                             | Basis                                         |
| --------------- | -------------------------------------------------- | --------------------------------------------- |
| RPO (data loss) | ≤ 24 hours (≤ 1 hour if `BACKUP_INTERVAL_HOURS=1`) | Backup interval                               |
| RTO (downtime)  | ≤ 4 hours                                          | Restore of a single SQLite file plus redeploy |
| Audit log RPO   | ≈ 0                                                | Continuous JSONL shipping to the SIEM         |

## Disaster recovery procedure

1. **Declare** — the incident commander confirms data loss or host failure
   (see [incident-response.md](incident-response.md)).
2. **Provision** — deploy the API and frontend from the last signed release to
   a clean host; restore secrets (`SECURITY_SECRET`, `DATA_ENCRYPTION_KEY`,
   TLS keys) from the secrets manager. Without `DATA_ENCRYPTION_KEY`, backups
   cannot be decrypted — keep it in escrow with two custodians.
3. **Select backup** — newest backup whose checksum matches its `.sha256` file;
   prefer the offsite copy if the primary host is suspected compromised.
4. **Restore** — `go run ./cmd/backup restore <name>` (restores to `DB_PATH`).
5. **Verify** — integrity check, audit chain verification from the admin
   console, sign-in tests for each role.
6. **Invalidate sessions** if compromise is suspected: rotate
   `SECURITY_SECRET` (invalidates every token) and force password resets.
7. **Reopen** and record actual RPO/RTO in the post-incident review.

## Secure disposal

Expired backups are overwritten before deletion. Decommissioned disks and
offsite media are wiped per NIST SP 800-88 (cryptographic erase is sufficient
because all backups are encrypted: destroying the key renders copies
unreadable). Disposal is recorded in the change log.
