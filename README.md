# Attender Go Backend (`attendergolang`)

Go REST API for the **Attender** classroom attendance platform, built with **Fiber v2**, **GORM + SQLite**, and **Clean Architecture**.

## Architecture

```text
cmd/
  app/       Fiber server wiring and graceful shutdown
  migrate/   SQLite schema migrations & indexes
  seed/      Demo workspace seeder (--clear supported)
internal/
  config/         Environment configuration & RBAC permissions
  database/       GORM SQLite connection (WAL + FK pragmas), AutoMigrate, indexes
  domain/         Pure entities, sentinel errors, value objects, repository ports
  application/    DTOs (validator/v10) and business use-case services
  infrastructure/ GORM SQLite repositories, JWT (HS256) & Bcrypt security
  presentation/   Fiber handlers, JWT/Role middleware, router & response envelope
  utils/          Validation wrapper & cryptographic session code generators
```

## Quick Start

1. Copy `.env.example` to `.env` (optional; safe local dev defaults apply automatically):
   ```sh
   cp .env.example .env
   ```
2. Run migrations & optional demo seed:
   ```sh
   go run ./cmd/migrate
   go run ./cmd/seed
   ```
3. Start the API server (`:8080` by default):
   ```sh
   go run ./cmd/app
   ```

## Core Endpoints (`/api/v1`)

| Group | Routes | Access |
|---|---|---|
| **Health** | `GET /health`, `GET /api/v1/health` | Public |
| **Auth** | `POST /auth/signup`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout` | Public / JWT |
| **Profile & Onboarding** | `GET /profile`, `PUT /profile`, `POST /profile/onboarding` | JWT |
| **Classes & Directory** | `GET/POST /classes`, `GET/PUT/DELETE /classes/:id`, `GET/POST /classes/students`, `POST /classes/students/bulk` | RBAC (`teacher` / `student`) |
| **Live Sessions** | `GET/POST /sessions`, `POST /sessions/:classId/rotate`, `POST /sessions/:classId/close` | RBAC |
| **Attendance & Roster** | `POST /attendance/checkin`, `GET /attendance/receipts`, `GET /attendance/sessions/:sessionId/roster`, `PATCH /attendance/sessions/:sessionId/roster/:studentId` | RBAC |
| **Excuse Requests** | `GET /requests`, `POST /requests`, `PATCH /requests/:id/review` | RBAC |

## Verification

```sh
gofmt -l .
go vet ./...
go build ./...
go test -v ./...
```
