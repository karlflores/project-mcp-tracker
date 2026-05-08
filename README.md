# project-mcp-tracker

A locally-hosted Go REST API that acts as a structured project planning database for coding agents. It stores implementation plans — broken into epics, features, and tasks — and exposes them over both a standard REST API and an MCP server so that agents (Claude, Codex, etc.) can query and update state programmatically.

## What It Does

Agents like Claude can use this tool to maintain a living project plan without relying on files or memory. The plan is stored in Postgres and survives across sessions. Agents can:

- Scaffold an entire project hierarchy in one call (`scaffold_project`)
- Track epics, features, tasks, user stories, and backlog items with status
- Record architectural decisions, goals, and tech stack choices
- Analyse the feature dependency graph for cycles, bottlenecks, and complexity
- Detect scope conflicts — features in the same domain with no dependency edge
- Simulate proposed dependency edges before committing them
- Export the full plan as Markdown at any time
- Start a session, begin a feature, and wrap it up with **single compound tool calls** — reducing round-trips in agentic workflows

The intended workflow is: human describes what they want to build → agent calls `scaffold_project` → agent drives implementation by reading and updating plan state as it works.

## Practical Example

Here is what a typical agentic session looks like end-to-end. The comments show which MCP tools are called.

```
# --- Session start ---
start_session(path="/home/user/repos/my-app")
# → returns project, roadmap, and open decisions in one call

# --- Begin a feature ---
start_feature(feature_id="...", branch_name="feat/add-auth")
# → links branch, marks feature in_progress, returns feature + task list

# Agent now works through the tasks:
update_task_status(task_id="...", status="completed")   # ×N as tasks are done

# --- Wrap up the feature ---
complete_feature(feature_id="...", commit_hash="a3f9c12")
# → marks all remaining tasks completed, records commit, marks feature completed

# --- Record a discovery during implementation ---
add_gap(project_id="...", title="Rate limiting not scoped", severity="medium")

# --- Finish session ---
export_project(project_id="...")
# → full Markdown snapshot of the current plan
```

Without the workflow tools the same session requires: `get_project_context` + `get_roadmap` + `list_decisions` + `update_feature_status` + `link_branch` + `get_feature` + `list_tasks` + `update_task_status`×N + `set_commit` + `update_feature_status`. The compound tools cut this to three calls for the bookkeeping work.

## Features

- **Project hierarchy**: projects → goals → epics → features → tasks → user stories
- **Status tracking**: `not_started | in_progress | completed | failed` on features and tasks
- **Scope field on features**: optional free-text domain tag (e.g. `auth`, `payments/db`) used to surface implicit coupling
- **Backlog**: bugs, ideas, tech debt, questions — promotable to features
- **Tech stack**: versioned entries with rationale, orderable
- **Architectural decisions**: open/resolved/deferred lifecycle with outcome and rationale
- **Project goals**: prioritised, achievable milestones
- **Codebase documents**: architecture, coding style, patterns, any reference material
- **Dependency graph**: directed edges between features with cycle detection, topological ordering, BFS connected components, and greedy graph colouring for independent work sets
- **Scope conflict analysis**: identifies same-scope feature pairs with no dependency edge
- **Proposed edge simulation**: `check_proposed_dependencies` clones the graph, injects edges, and reports cycles, depth changes, and new bottlenecks without persisting anything
- **Complexity report**: critical nodes (in-degree ≥ 3), depth, largest component, graph colouring
- **Roadmap view**: computed aggregate across epics and features
- **Full Markdown export**: one call produces a complete plan document
- **Search**: find features and tasks by name substring, optionally scoped to a project
- **Batch creates**: `batch_create_*` tools for goals, epics, tech stack, decisions, user stories, features
- **`scaffold_project`**: create an entire project with goals, tech stack, decisions, epics, and features in one atomic MCP call
- **Workflow compound tools**: `start_session`, `start_feature`, `complete_feature` replace multi-step sequences with single calls
- **REST API** (chi) + **MCP server** (SSE or stdio) from a single binary
- **Auto-migrations** on startup

## Requirements

- Go 1.22+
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
# Edit DB_URL to point at your local Postgres

# 2. Apply migrations and start
make migrate-up
make run
```

## Project Context File

Each repository stores a `.mcp-tracker.json` file in its root that links it to a project ID:

```json
{
  "project_id": "550e8400-e29b-41d4-a716-446655440000",
  "server": "http://localhost:8081"
}
```

**At the start of every session**, call `start_session(path)` with the repo root. It reads this file and returns the project, roadmap, and open decisions in a single call — no follow-up lookups required.

**First-time setup** — either:
- Pass `repo_path` to `scaffold_project` and the file is written automatically, or
- Call `init_project_context(project_id, path)` after `create_project`

This file can be committed to the repository so the whole team shares the same project context.

## Connecting Claude to the MCP Server

In your Claude Desktop or Claude Code MCP configuration:

```json
{
  "mcpServers": {
    "project-tracker": {
      "url": "http://localhost:8081/sse"
    }
  }
}
```

For stdio transport, set `MCP_TRANSPORT=stdio` and point Claude at the binary directly.

## Configuration

All configuration is via environment variables (see `.env.example`):

| Variable | Default | Description |
|---|---|---|
| `DB_URL` | *(required)* | PostgreSQL connection string |
| `PORT` | `8080` | HTTP API port |
| `MCP_PORT` | `8081` | MCP server port (SSE transport) |
| `MCP_BASE_URL` | `http://localhost:8081` | Public base URL for SSE message endpoint |
| `MCP_TRANSPORT` | `sse` | `sse \| stdio` |
| `LOG_LEVEL` | `info` | `debug \| info \| warn \| error` |
| `ENV` | `development` | `development \| production` |
| `AUTO_MIGRATE` | `true` | Run migrations on startup |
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

## MCP Tools

Tools are organized by category. All tools are callable from any MCP-compatible agent.

### Workflow (compound tools)

These replace common multi-step sequences with a single atomic call. Use them instead of the individual tools they subsume.

| Tool | Replaces | Description |
|---|---|---|
| `start_session` | `get_project_context` + `get_roadmap` + `list_decisions` | Read `.mcp-tracker.json`, return project + roadmap + open decisions |
| `start_feature` | `link_branch` + `update_feature_status` + `get_feature` + `list_tasks` | Link branch, mark in_progress, return feature with tasks |
| `complete_feature` | `update_task_status`×N + `set_commit` + `update_feature_status` | Mark all tasks done, record commit, mark feature completed |

### Session Context

| Tool | Description |
|---|---|
| `start_session` | **Primary session-start tool** — reads `.mcp-tracker.json` and returns project + roadmap + open decisions |
| `get_project_context` | Read `.mcp-tracker.json` from a repo root and return the linked project |
| `init_project_context` | Write `.mcp-tracker.json` to a repo root, linking it to a project ID |

### Project & Scaffold

| Tool | Description |
|---|---|
| `scaffold_project` | Create a full project hierarchy (goals, tech stack, decisions, epics, features) in one call; optionally writes `.mcp-tracker.json` via `repo_path` |
| `list_projects` | List all projects with optional status filter |
| `get_project` | Get a single project by ID |
| `get_roadmap` | Get the computed roadmap view for a project |
| `export_project` | Export the full project plan as Markdown |
| `get_working_branch` | Get the active git branch for a project |
| `set_working_branch` | Update the active git branch |

### Goals

| Tool | Description |
|---|---|
| `list_goals` | List all goals for a project |
| `mark_goal_achieved` | Mark a goal as achieved |
| `batch_create_goals` | Create multiple goals in one call |

### Tech Stack

| Tool | Description |
|---|---|
| `list_tech_stack` | List tech stack entries for a project |
| `batch_create_tech_stack` | Create multiple tech stack entries in one call |

### Decisions

| Tool | Description |
|---|---|
| `list_decisions` | List architectural decisions for a project |
| `resolve_decision` | Mark a decision as resolved with outcome and rationale |
| `defer_decision` | Defer a decision with a reason |
| `batch_create_decisions` | Create multiple decisions in one call |

### Epics

| Tool | Description |
|---|---|
| `list_epics` | List epics for a project |
| `move_epic` | Move an epic to a different position |
| `reorder_epics` | Reorder all epics at once |
| `batch_create_epics` | Create multiple epics in one call |

### Features

| Tool | Description |
|---|---|
| `get_feature` | Get a feature by ID — **always includes full task list**, no separate `list_tasks` needed |
| `list_features` | List features for a project (filterable by epic, status, and type) |
| `find_features` | Search features by name substring; optionally scoped to a project |
| `create_feature` | Create a feature with optional scope tag |
| `update_feature` | Update a feature's fields including scope |
| `update_feature_status` | Update feature status |
| `delete_feature` | Delete a feature |
| `link_branch` | Set the git branch for a feature |
| `set_commit` | Record the wrap commit hash for a feature |
| `move_feature` | Move a feature to a target position |
| `reorder_features` | Reorder features by submitting full desired order |
| `batch_create_features` | Create multiple features in one call |

### Tasks

| Tool | Description |
|---|---|
| `list_tasks` | List tasks for a feature |
| `find_tasks` | Search tasks by name substring; includes `project_id` and `feature_name` in results |
| `update_task_status` | Update task status |
| `move_task` | Move a task to a different feature |
| `reorder_tasks` | Reorder tasks within a feature |

### User Stories

| Tool | Description |
|---|---|
| `list_user_stories` | List user stories for a feature |
| `batch_create_user_stories` | Create multiple user stories in one call |

### Backlog

| Tool | Description |
|---|---|
| `list_backlog` | List backlog items for a project |
| `add_backlog_item` | Add a bug, idea, tech debt, or question to the backlog |
| `update_backlog_status` | Update backlog item status |
| `promote_backlog_to_feature` | Promote a backlog item into a proper feature |

### Documents

| Tool | Description |
|---|---|
| `list_documents` | List documents for a project |
| `get_document` | Get a document by ID |
| `search_documents` | Full-text search across project documents |

### Dependency Graph

| Tool | Description |
|---|---|
| `get_dependency_graph` | Get the full feature dependency graph with topology |
| `add_dependency` | Add a directed dependency edge between features |
| `remove_dependency` | Remove a dependency edge |
| `get_complexity_report` | Analyse the graph: critical nodes, depth, components, colouring |
| `get_independent_sets` | Get groups of features that can be worked on in parallel |
| `check_proposed_dependencies` | Simulate proposed edges — reports cycles, depth changes, new bottlenecks |
| `get_scope_conflicts` | Find same-scope features with no dependency edge (implicit coupling) |

### Gaps

| Tool | Description |
|---|---|
| `list_gaps` | List identified gaps/risks for a project |
| `add_gap` | Record a gap or risk with severity |
| `update_gap` | Update a gap's details |
| `resolve_gap` | Mark a gap as resolved |
| `acknowledge_gap` | Acknowledge a gap without resolving it |

## REST API

Base path: `/api/v1`

### Projects

| Method | Path | Description |
|---|---|---|
| `POST` | `/projects` | Create a project |
| `GET` | `/projects` | List projects (filter by `?status=`) |
| `GET` | `/projects/{id}` | Get a project |
| `PUT` | `/projects/{id}` | Update a project |
| `DELETE` | `/projects/{id}` | Delete a project |
| `PATCH` | `/projects/{id}/status` | Update project status |
| `PATCH` | `/projects/{id}/working-branch` | Set active git branch |
| `GET` | `/projects/{id}/roadmap` | Get roadmap view |
| `GET` | `/projects/{id}/export` | Export project as Markdown |

### Goals

| Method | Path | Description |
|---|---|---|
| `POST` | `/projects/{id}/goals` | Create a goal |
| `GET` | `/projects/{id}/goals` | List goals |
| `GET` | `/goals/{id}` | Get a goal |
| `PUT` | `/goals/{id}` | Update a goal |
| `DELETE` | `/goals/{id}` | Delete a goal |
| `PATCH` | `/goals/{id}/achieved` | Mark achieved |
| `PATCH` | `/goals/{id}/reorder` | Move to position |
| `PUT` | `/projects/{id}/goals/order` | Bulk reorder |

### Tech Stack

| Method | Path | Description |
|---|---|---|
| `POST` | `/projects/{id}/techstack` | Add a tech stack entry |
| `GET` | `/projects/{id}/techstack` | List tech stack |
| `GET` | `/techstack/{id}` | Get an entry |
| `PUT` | `/techstack/{id}` | Update an entry |
| `DELETE` | `/techstack/{id}` | Delete an entry |
| `PATCH` | `/techstack/{id}/reorder` | Move to position |
| `PUT` | `/projects/{id}/techstack/order` | Bulk reorder |

### Decisions

| Method | Path | Description |
|---|---|---|
| `POST` | `/projects/{id}/decisions` | Create a decision |
| `GET` | `/projects/{id}/decisions` | List decisions |
| `GET` | `/decisions/{id}` | Get a decision |
| `PUT` | `/decisions/{id}` | Update a decision |
| `DELETE` | `/decisions/{id}` | Delete a decision |
| `PATCH` | `/decisions/{id}/resolve` | Resolve with outcome |
| `PATCH` | `/decisions/{id}/defer` | Defer with reason |
| `PATCH` | `/decisions/{id}/reopen` | Reopen |

### Epics

| Method | Path | Description |
|---|---|---|
| `POST` | `/projects/{id}/epics` | Create an epic |
| `GET` | `/projects/{id}/epics` | List epics |
| `GET` | `/epics/{id}` | Get an epic |
| `PUT` | `/epics/{id}` | Update an epic |
| `DELETE` | `/epics/{id}` | Delete an epic |
| `PATCH` | `/epics/{id}/reorder` | Move to position |
| `PUT` | `/projects/{id}/epics/order` | Bulk reorder |

### Features

| Method | Path | Description |
|---|---|---|
| `POST` | `/projects/{id}/features` | Create a feature |
| `GET` | `/projects/{id}/features` | List features |
| `GET` | `/features/search` | Search features by name (`?q=`, optional `?project_id=`, `?limit=`, `?offset=`) |
| `GET` | `/features/{id}` | Get a feature |
| `PUT` | `/features/{id}` | Update a feature |
| `DELETE` | `/features/{id}` | Delete a feature |
| `PATCH` | `/features/{id}/status` | Update status |
| `PATCH` | `/features/{id}/branch` | Set git branch |
| `PATCH` | `/features/{id}/commit` | Record wrap commit |
| `PATCH` | `/features/{id}/reorder` | Move to position |
| `PUT` | `/projects/{id}/features/order` | Bulk reorder |

### Tasks

| Method | Path | Description |
|---|---|---|
| `POST` | `/features/{id}/tasks` | Create a task |
| `GET` | `/features/{id}/tasks` | List tasks |
| `GET` | `/tasks/search` | Search tasks by name (`?q=`, optional `?project_id=`, `?limit=`, `?offset=`) |
| `GET` | `/tasks/{id}` | Get a task |
| `PUT` | `/tasks/{id}` | Update a task |
| `DELETE` | `/tasks/{id}` | Delete a task |
| `PATCH` | `/tasks/{id}/status` | Update status |
| `PATCH` | `/tasks/{id}/reorder` | Move to position |
| `PUT` | `/features/{id}/tasks/order` | Bulk reorder |

### User Stories

| Method | Path | Description |
|---|---|---|
| `POST` | `/features/{id}/userstories` | Create a user story |
| `GET` | `/features/{id}/userstories` | List user stories |
| `GET` | `/userstories/{id}` | Get a user story |
| `PUT` | `/userstories/{id}` | Update a user story |
| `DELETE` | `/userstories/{id}` | Delete a user story |

### Backlog

| Method | Path | Description |
|---|---|---|
| `POST` | `/projects/{id}/backlog` | Add a backlog item |
| `GET` | `/projects/{id}/backlog` | List backlog |
| `GET` | `/backlog/{id}` | Get an item |
| `PUT` | `/backlog/{id}` | Update an item |
| `DELETE` | `/backlog/{id}` | Delete an item |
| `PATCH` | `/backlog/{id}/status` | Update status |
| `POST` | `/backlog/{id}/promote` | Promote to feature |

### Documents

| Method | Path | Description |
|---|---|---|
| `POST` | `/projects/{id}/documents` | Create a document |
| `GET` | `/projects/{id}/documents` | List documents |
| `GET` | `/documents/{id}` | Get a document |
| `PUT` | `/documents/{id}` | Update a document |
| `DELETE` | `/documents/{id}` | Delete a document |

### Dependency Graph

| Method | Path | Description |
|---|---|---|
| `GET` | `/projects/{id}/graph` | Get dependency graph |
| `POST` | `/projects/{id}/graph/edges` | Add a dependency edge |
| `DELETE` | `/projects/{id}/graph/edges` | Remove a dependency edge |
| `GET` | `/projects/{id}/graph/complexity` | Get complexity report |
| `GET` | `/projects/{id}/graph/independent-sets` | Get parallel work sets |
| `POST` | `/projects/{id}/graph/check` | Simulate proposed edges |
| `GET` | `/projects/{id}/graph/scope-conflicts` | Get scope conflict pairs |

### Gaps

| Method | Path | Description |
|---|---|---|
| `POST` | `/projects/{id}/gaps` | Record a gap or risk |
| `GET` | `/projects/{id}/gaps` | List gaps |
| `GET` | `/gaps/{id}` | Get a gap |
| `PUT` | `/gaps/{id}` | Update a gap |
| `DELETE` | `/gaps/{id}` | Delete a gap |
| `PATCH` | `/gaps/{id}/resolve` | Resolve a gap |
| `PATCH` | `/gaps/{id}/acknowledge` | Acknowledge a gap |

### Health

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Returns `{"status":"ok","db":"ok"}` |

All responses use a consistent envelope:

```json
{ "data": { ... }, "error": null }
{ "data": null, "error": { "code": "NOT_FOUND", "message": "..." } }
```

## Real-time WebSocket

The server exposes a single WebSocket endpoint that pushes live mutation events to connected clients. The frontend (Phase 15) uses this to avoid polling.

### Endpoint

```
GET /api/v1/ws?project_id=<uuid>
```

Upgrade the connection to WebSocket once per active project view. The server sends JSON messages whenever a row in `projects`, `epics`, `features`, `tasks`, or `backlog_items` is inserted, updated, or deleted in that project.

### Message format

```json
{ "event": "tasks.update", "id": "<uuid>", "project_id": "<uuid>" }
```

`event` is `<table>.<action>` where action is one of `insert`, `update`, `delete`. The payload is intentionally minimal — the client re-fetches the full resource on receipt rather than trusting stale embedded data.

### How it works

1. Postgres triggers call `pg_notify('tracker_events', <json>)` on every mutation.
2. A dedicated `pgx.Conn` (not from the pool) runs `LISTEN tracker_events` and forwards notifications to an in-memory `Hub`.
3. The Hub fans out each event only to WebSocket connections subscribed to the matching `project_id`.
4. Slow clients are dropped (non-blocking send) so one lagging browser can't stall the hub.

### Quick test

```bash
# requires wscat: npm i -g wscat
wscat --connect "ws://localhost:8080/api/v1/ws?project_id=<uuid>"
```

Or with `websocat`:

```bash
websocat "ws://localhost:8080/api/v1/ws?project_id=<uuid>"
```

Then make any REST mutation to that project and watch events arrive.

---

## Importing an Existing Plan

There is no parser-based import endpoint. Instead, give Claude (or another agent) access to this MCP server and include this in your system prompt:

> "Read the attached project plan. Use `scaffold_project` to create the project hierarchy, then fill in remaining details using the batch create tools (`batch_create_goals`, `batch_create_epics`, `batch_create_features`, etc.) and the dependency tools to wire up edges."

The agent-native approach handles non-standard markdown formats, ambiguous status fields, and edge cases far better than any heuristic parser.

## Integration Tests

Integration tests require a real PostgreSQL instance:

```bash
export TEST_DB_URL=postgres://user:pass@localhost:5432/testdb?sslmode=disable
make test-integration
```

Tests run all repository operations against a real database and roll back after each test via subtransactions.

## Architecture

```
cmd/api/          — binary entrypoint (wires config → db → repos → services → router + mcp)
cmd/migrate/      — standalone migration runner
internal/
  config/         — env-var config struct
  domain/         — pure Go types, no framework dependencies
  repository/     — interfaces + postgres implementations (pgx/v5)
  service/        — business logic, depends on repository interfaces only
  api/            — chi router, middleware, handlers, response envelope
mcp/
  server.go       — MCP server init and transport selection
  tools/          — one file per domain area, tool registrations
migrations/       — SQL files embedded in the binary via go:embed
```

Dependencies: `pgx/v5`, `chi`, `mark3labs/mcp-go`, `golang-migrate`, `google/uuid`, `stretchr/testify`.
