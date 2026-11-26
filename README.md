# ⏰ Time Entry API

REST API for project-based time tracking, built with Go, PostgreSQL, and Gin. The codebase emphasizes separation of concerns and resource-scoped RBAC authorization.

## Architecture

The application follows a ports-and-adapters style. HTTP handlers translate requests into application inputs; application services enforce business rules and depend on repository interfaces; PostgreSQL adapters implement those interfaces.

```text
HTTP request
    │
    ▼
Gin handler ── JWT / RBAC middleware
    │
    ▼
Application service
    │ repository port
    ▼
PostgreSQL adapter ── GORM ── PostgreSQL
```

```text
cmd/
  api/                 API entrypoint
  migrate/             Database migration entrypoint
database/migrations/   Versioned SQL migrations
internal/
  application/         Services, domain types, DTOs, and ports
  adapters/postgres/   PostgreSQL repository implementations
  transport/http/      Gin handlers, routes, and middleware
  bootstrap/           Dependency wiring
  platform/            Infrastructure integrations
  shared/              Shared errors, validation, dates, and HTTP helpers
```

### Authorization model

The API authenticates requests with signed JWTs and checks permissions in middleware before invoking protected handlers. Permission grants can be global or scoped to a project:

- Global permissions include `user.read`, `project.create`, and `event.delete`.
- `project.clock` requires a `projectId` and is checked against the project in the route.
- `PUT /users/{id}/permissions` replaces a user's grant set. Duplicate grants are normalized, and resource-scoped grants are validated against existing projects.

The permission catalog and resource requirements are defined in `internal/application/permission`. Authorization checks are implemented by the permission service and PostgreSQL adapter.

### Application domains

- **Auth** — registration, login, bcrypt password hashing, and 24-hour JWTs.
- **Users** — profile management and permission assignment.
- **Projects** — project lifecycle and project access for time entry.
- **Events** — holiday and personal vacation ranges that can block entries.
- **Clock** — time-entry creation and retrieval, with work-date and daily-limit rules.

## API

All endpoints are prefixed with `/v1`. The Swagger UI is available at `/docs/index.html` when the API is running. Documentation is generated from annotations in the HTTP handlers with Swaggo.

| Resource | Endpoints |
| --- | --- |
| Authentication | `POST /auth/register`, `POST /auth/login` |
| Users | CRUD, authenticated profile, permission assignment |
| Projects | CRUD, projects available to the authenticated user |
| Events | CRUD, filtering by name, type, and date range |
| Time entries | Create under a project, list the authenticated user's entries |

Protected endpoints use a bearer token:

```http
Authorization: Bearer <accessToken>
```

Successful JSON responses use a standard envelope:

```json
{
  "process": "success",
  "body": {}
}
```

Errors use the same structure with `"process": "error"`. Delete operations return `204 No Content`. Paginated list endpoints accept `page` and `size` (defaults: 1 and 25; maximum size: 100). Time-entry retrieval requires `from` and `to` dates in `YYYY-MM-DD` format and optionally accepts `projectId`.

### Example requests

```sh
curl -X POST http://localhost:8080/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","password":"example-password"}'
```

```sh
curl -X POST http://localhost:8080/v1/projects/<project-id>/time-entries \
  -H 'Authorization: Bearer <accessToken>' \
  -H 'Content-Type: application/json' \
  -d '{"workDate":"2026-01-15","minutes":90,"note":"API implementation"}'
```

A time entry requires the `project.clock` grant for its project. A note is required when the user's daily total exceeds `dailyMinutes`.

## Local development

### Requirements

- Go 1.27.1 or a version compatible with `go.mod`.
- PostgreSQL compatible with the migrations in `database/migrations`.

### Configuration and run

```sh
docker compose -f infra/docker-compose.yml up -d
cp .env.example .env
go run ./cmd/migrate
go run ./cmd/api
```


### Tests and static analysis

```sh
go test ./...
go vet ./...
```

Application service tests use fakes and do not require a running database.

## Business rules

- Work dates cannot be in the future.
- Inactive projects and blocking events prevent time-entry creation.
- A note is required when a user's daily total exceeds their configured daily minutes.
- Time-entry queries require an ordered date range whose `from`/`to` difference is at most 31 days.
- Vacation events are user-specific; holiday events are not associated with a user.

## Current scope

- Registration creates a user and returns a token, but does not assign initial permissions.
- The user-management create endpoint accepts a name and email but does not provision a password. Temporary-password expiration, forced password changes, and password reset are not implemented.
- There is no bootstrap command or seed for assigning the first administrative permission set.
- The daily-limit check occurs before insertion; concurrent requests are not serialized around that check.
- A rate-limiting middleware is present but is not enabled in the router.
