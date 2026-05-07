# project-mcp-tracker

A locally-hosted Go REST API that acts as a structured project planning database for coding agents. It stores implementation plans — broken into epics, features, and tasks — and exposes them over both a standard REST API and an MCP server so that agents (Claude, Codex, etc.) can query and update state programmatically.

## Features

- Structured project plans: projects → epics → features/phases → tasks
- Task and feature status tracking (`not_started | in_progress | completed | failed`)
- Git branch metadata: active working branch, feature branch, wrap commit hash
- Backlog tracking: bugs, ideas, tech debt, questions — promotable to features
- Codebase documentation store: architecture, coding style, patterns
- Roadmap view: computed aggregate across epics and features
- Full Markdown export
- REST API (chi) + MCP server (SSE or stdio transport) from a single binary

## Requirements

- Go 1.26+
- PostgreSQL 16
- Docker / Podman (optional, for containerised setup)

## Quick Start (Docker)

```bash
# 1. Copy env file
cp .env.example .env

# 2. Start postgres + api
make docker-up

# 3. Check health
curl http://localhost:8080/health
```

The REST API is available at `http://localhost:8080/api/v1`.
The MCP SSE server is available at `http://localhost:8081`.

## Quick Start (local)

```bash
# 1. Copy and configure env
cp .env.example .env
# Edit DB_URL to point at your local postgres

# 2. Apply migrations and start
make migrate-up
make run
```

## Configuration

All configuration is via environment variables (see `.env.example`):

| Variable | Default | Description |
|---|---|---|
| `DB_URL` | *(required)* | PostgreSQL connection string |
| `PORT` | `8080` | HTTP API port |
| `MCP_PORT` | `8081` | MCP server port (SSE transport) |
| `LOG_LEVEL` | `info` | `debug | info | warn | error` |
| `ENV` | `development` | `development | production` |
| `AUTO_MIGRATE` | `true` | Run migrations on startup |
| `MCP_TRANSPORT` | `sse` | `sse | stdio` |
| `CORS_ALLOWED_ORIGINS` | `*` | Comma-separated allowed origins |

## Make Targets

| Target | Description |
|---|---|
| `make build` | Build the API binary → `bin/mcp-tracker` |
| `make build-migrate` | Build the migration runner → `bin/migrate` |
| `make run` | Build and run the API locally |
| `make test` | Run unit tests with race detector and coverage |
| `make test-integration` | Run integration tests (requires `TEST_DB_URL`) |
| `make lint` | Run golangci-lint |
| `make migrate-up` | Apply all pending migrations |
| `make migrate-down` | Roll back the last migration |
| `make migrate-down-all` | Roll back all migrations |
| `make docker-build` | Build the Docker image |
| `make docker-up` | Start postgres + api via docker-compose |
| `make docker-down` | Stop docker-compose services |
| `make docker-logs` | Tail api container logs |
| `make docker-clean` | Stop services and remove volumes |
| `make clean` | Remove build artifacts |

## REST API

Base path: `/api/v1`

| Resource | Endpoints |
|---|---|
| Projects | `POST /projects`, `GET /projects`, `GET /projects/{id}`, `PUT /projects/{id}`, `DELETE /projects/{id}`, `PATCH /projects/{id}/status`, `PATCH /projects/{id}/working-branch` |
| Roadmap | `GET /projects/{id}/roadmap` |
| Export | `GET /projects/{id}/export` |
| Goals | `POST /projects/{id}/goals`, `GET /projects/{id}/goals`, `GET /goals/{id}`, `PUT /goals/{id}`, `DELETE /goals/{id}`, `PATCH /goals/{id}/achieved`, `PATCH /goals/{id}/reorder`, `PUT /projects/{id}/goals/order` |
| Tech Stack | `POST /projects/{id}/techstack`, `GET /projects/{id}/techstack`, `GET /techstack/{id}`, `PUT /techstack/{id}`, `DELETE /techstack/{id}`, `PATCH /techstack/{id}/reorder`, `PUT /projects/{id}/techstack/order` |
| Decisions | `POST /projects/{id}/decisions`, `GET /projects/{id}/decisions`, `GET /decisions/{id}`, `PUT /decisions/{id}`, `DELETE /decisions/{id}`, `PATCH /decisions/{id}/resolve`, `PATCH /decisions/{id}/defer`, `PATCH /decisions/{id}/reopen` |
| Epics | `POST /projects/{id}/epics`, `GET /projects/{id}/epics`, `GET /epics/{id}`, `PUT /epics/{id}`, `DELETE /epics/{id}`, `PATCH /epics/{id}/reorder`, `PUT /projects/{id}/epics/order` |
| Features | `POST /projects/{id}/features`, `GET /projects/{id}/features`, `GET /features/{id}`, `PUT /features/{id}`, `DELETE /features/{id}`, `PATCH /features/{id}/status`, `PATCH /features/{id}/branch`, `PATCH /features/{id}/commit`, `PATCH /features/{id}/reorder`, `PUT /projects/{id}/features/order` |
| Tasks | `POST /features/{id}/tasks`, `GET /features/{id}/tasks`, `GET /tasks/{id}`, `PUT /tasks/{id}`, `DELETE /tasks/{id}`, `PATCH /tasks/{id}/status`, `PATCH /tasks/{id}/reorder`, `PUT /features/{id}/tasks/order` |
| Backlog | `POST /projects/{id}/backlog`, `GET /projects/{id}/backlog`, `GET /backlog/{id}`, `PUT /backlog/{id}`, `DELETE /backlog/{id}`, `PATCH /backlog/{id}/status`, `POST /backlog/{id}/promote` |
| Documents | `POST /projects/{id}/documents`, `GET /projects/{id}/documents`, `GET /documents/{id}`, `PUT /documents/{id}`, `DELETE /documents/{id}` |

All responses use a consistent envelope:

```json
{ "data": { ... }, "error": null }
{ "data": null, "error": { "code": "NOT_FOUND", "message": "..." } }
```

## MCP Tools

The MCP server exposes the following tools to agents:

`list_projects`, `get_project`, `get_roadmap`, `get_working_branch`, `set_working_branch`, `list_goals`, `mark_goal_achieved`, `list_tech_stack`, `list_decisions`, `resolve_decision`, `defer_decision`, `move_epic`, `reorder_epics`, `get_feature`, `list_features`, `update_feature_status`, `link_branch`, `set_commit`, `move_feature`, `reorder_features`, `get_task`, `list_tasks`, `update_task_status`, `move_task`, `reorder_tasks`, `list_backlog`, `add_backlog_item`, `update_backlog_status`, `promote_backlog_to_feature`, `list_documents`, `get_document`, `search_documents`, `export_project`

## Integration Tests

Integration tests require a real PostgreSQL instance:

```bash
export TEST_DB_URL=postgres://user:pass@localhost:5432/testdb?sslmode=disable
make test-integration
```

## Architecture

```
cmd/api/          — binary entrypoint (wires config → db → services → router + mcp)
cmd/migrate/      — standalone migration runner
internal/
  config/         — env-var config struct
  domain/         — pure Go types, no dependencies
  repository/     — interfaces + postgres implementations
  service/        — business logic, depends on repository interfaces only
  api/            — chi router, middleware, handlers
mcp/              — MCP server and tool registrations
migrations/       — SQL migration files (embedded in binary)
```
