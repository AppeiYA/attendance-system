# Attendance System

A multi-tenant attendance management API written in Go. The service currently
includes tenant-user identity, platform-operator identity, and tenant-scoped
branch management. The HTTP API is documented in [docs/openapi.yaml](docs/openapi.yaml).

## Requirements

- Go version from [go.mod](go.mod)
- PostgreSQL
- Redis

## Local setup

1. Copy the example environment file and set the database, Redis, and
   application database-role credentials:

   ```sh
   cp .env.example .env
   ```

   The migration connection uses `DB_*`; the running API uses `APP_DB_*`.
   The runtime database role must exist, must not own the tables, and must not
   have `BYPASSRLS`, so PostgreSQL tenant policies remain effective.

2. Create the database and required database roles, then apply migrations:

   ```sh
   go run ./migrations --up
   ```

   This includes the tenant-isolated branch and department tables in migrations
   `000004_organization_branches` and `000005_organization_departments`.
   Migrations use the privileged `DB_*` connection and grant access to the
   configured `APP_DB_USER`.

3. Start the API:

   ```sh
   go run ./cmd/api
   ```

   By default, it listens on `:8080`; health is available at
   `http://localhost:8080/api/v1/healthz`.

The API and worker can also be built as Docker image targets using the root
[dockerfile](dockerfile). The worker is started separately with
`go run ./cmd/worker`.

## HTTP API

Routes below are shown relative to `API_BASE_URL`, which defaults to
`/api/v1`. The health endpoint returns a flat JSON object; other endpoints use
the standard `{ "success", "message", "data" }` response envelope. Errors use
the same envelope with `success: false`; unknown errors are logged and returned
as a generic `500`.

### System

| Method | Path | Auth | Purpose |
|---|---|---|---|
| GET | `/healthz` | none | Check PostgreSQL and Redis availability |

### Tenant users

| Method | Path | Auth | Extra rate limit |
|---|---|---|---|
| POST | `/auth/register` | none | IP |
| POST | `/auth/verify-email` | none | IP |
| POST | `/auth/resend-verification` | none | IP |
| POST | `/auth/login` | none | IP and IP + email hash |
| POST | `/auth/refresh` | none | IP |
| POST | `/auth/logout` | none | IP |
| POST | `/auth/forgot-password` | none | IP |
| POST | `/auth/reset-password` | none | IP |
| POST | `/auth/select-tenant` | user access token | none |
| POST | `/auth/logout-all` | user access token | none |
| POST | `/auth/change-password` | user access token | none |
| GET | `/me` | user access token | none |
| PATCH | `/me` | user access token | none |
| GET | `/me/sessions` | user access token | none |
| DELETE | `/me/sessions/:sessionID` | user access token | none |

The user middleware rejects platform tokens, even if their signature is valid.

### Branches

Branch routes require a tenant-user bearer token for an active tenant. The
tenant is taken from the token; clients do not provide a tenant ID in branch
requests. PostgreSQL row-level security also enforces this tenant boundary.

| Method | Path | Auth | Purpose |
|---|---|---|---|
| POST | `/branches` | user access token | Create a branch |
| GET | `/branches` | user access token | List branches (`limit` defaults to 100 and is capped at 100; `offset` defaults to 0) |
| GET | `/branches/:branchID` | user access token | Get a branch |
| PUT | `/branches/:branchID` | user access token | Update a branch |
| POST | `/branches/:branchID/activate` | user access token | Activate a branch |
| POST | `/branches/:branchID/deactivate` | user access token | Deactivate a branch |

Branch names are unique within a tenant.

Departments are tenant-scoped in the same way, and department names are unique
within a tenant.

| Method | Path | Auth | Purpose |
|---|---|---|---|
| POST | `/departments` | user access token | Create a department |
| GET | `/departments` | user access token | List departments (`limit` defaults to 100 and is capped at 100; `offset` defaults to 0) |
| GET | `/departments/:departmentID` | user access token | Get a department |
| PUT | `/departments/:departmentID` | user access token | Update a department |
| POST | `/departments/:departmentID/activate` | user access token | Activate a department |
| POST | `/departments/:departmentID/deactivate` | user access token | Deactivate a department |

### Platform operators

| Method | Path | Auth | Extra controls |
|---|---|---|---|
| POST | `/platform/auth/login` | none | Platform IP allowlist, IP limit, and IP + email limit |
| POST | `/platform/auth/refresh` | none | Platform IP allowlist and IP limit |
| POST | `/platform/auth/logout` | none | Platform IP allowlist and IP limit |
| GET | `/platform/auth/me` | platform access token | Platform IP allowlist |
| POST | `/platform/auth/logout-all` | platform access token | Platform IP allowlist |

The platform middleware rejects tenant-user tokens. When configured,
`PLATFORM_IP_ALLOWLIST` applies to every platform route before authentication.

See the [OpenAPI specification](docs/openapi.yaml) for request/response
schemas, validation rules, and status codes.

## Architecture

The code is organized around domain modules and ports:

- `internal/identity`, `internal/platform`, and `internal/organization` each
  expose a module containing the domain's inbound port.
- Each module constructs its use cases outside `internal/app`.
- Adapters implement outbound ports (for example Postgres persistence) and
  inbound ports (HTTP handlers).
- `internal/app` composes the modules with infrastructure and mounts their
  handlers; it does not contain domain construction logic.

## Development

Run the test suite:

```sh
go test ./...
```

Additional domain and infrastructure documentation is in
[docs/identity.md](docs/identity.md) and [docs/redis-sessions.md](docs/redis-sessions.md).
