# Project MCP Tracker — Implementation Plan

## Overview

A locally-hosted (cloud-deployable) Go REST API that acts as a structured project planning database for coding agents. It exposes project plans — broken into epics, features/phases, and tasks — as well as codebase documentation (style guides, architecture notes, patterns) via both a standard REST interface and an MCP server layer so that agents (Claude, Codex, etc.) can query and update state programmatically.

---

## Goals

- Store and query structured implementation plans (projects → epics → features/phases → tasks)
- Track task and feature status (not_started | in_progress | completed | failed)
- Store per-feature success criteria, testing criteria, and notes
- Support incremental development: agent picks next feature, records the working branch, does the work, user reviews and decides what to do next
- Store the project's active working branch so an agent can resume work on the correct branch without user re-prompting
- Provide a high-level roadmap view (derived from epics/features) — no additional data entry required
- Store and retrieve codebase documentation (style, architecture, paradigms, patterns)
- Export any project as a structured Markdown document
- Serve all of the above through an MCP tool layer consumable by coding agents
- Concurrency-safe; deployable as a single Docker image against a managed Postgres instance

---

## Tech Stack

| Concern | Choice | Reason |
|---|---|---|
| Language | Go 1.26+ | Single binary, strong concurrency primitives, fast |
| HTTP router | `go-chi/chi v5` | Lightweight, idiomatic, middleware-friendly |
| Database | PostgreSQL 16 | ACID, JSONB support, good Go ecosystem |
| DB driver | `jackc/pgx/v5` | Fastest pg driver, native context/cancel support |
| Migrations | `golang-migrate/migrate/v4` | SQL-file-based, embeddable |
| Config | `caarlos0/env` | Zero-dependency env-var config structs |
| Validation | `go-playground/validator/v10` | Declarative struct-tag validation |
| Testing | `stretchr/testify` + `DATA-DOG/go-sqlmock` or `pgxmock` | Familiar assertions, repository mocking |
| MCP server | `mark3labs/mcp-go` | Go-native MCP SDK |
| Containerisation | Docker / Podman | Single-image deployment |

---

## Domain Model

```
Project
  ├── id                  uuid PK
  ├── name                text NOT NULL
  ├── description         text (markdown — overview / elevator pitch)
  ├── status              text CHECK (planning | active | on_hold | completed | archived) DEFAULT 'planning'
  ├── default_branch      text NOT NULL DEFAULT 'main'
  ├── working_branch      text (nullable — currently active feature branch)
  ├── definition_of_done  text (markdown — project-level completion criteria)
  ├── definition_of_ready text (markdown — checklist before implementation begins)
  ├── created_at          timestamptz
  └── updated_at          timestamptz

ProjectGoal  (what the project is trying to achieve — queryable by agents to verify alignment)
  ├── id          uuid PK
  ├── project_id  uuid FK → projects ON DELETE CASCADE
  ├── description text NOT NULL (markdown — a single goal statement)
  ├── achieved    bool NOT NULL DEFAULT false
  ├── order_index int  NOT NULL
  ├── created_at  timestamptz
  └── updated_at  timestamptz

TechStackEntry  (structured technology choices — agents query this before making implementation decisions)
  ├── id          uuid PK
  ├── project_id  uuid FK → projects ON DELETE CASCADE
  ├── concern     text NOT NULL  (e.g. "HTTP Router", "Database", "Testing")
  ├── choice      text NOT NULL  (e.g. "chi", "PostgreSQL 16", "testify")
  ├── rationale   text           (why this choice was made)
  ├── order_index int  NOT NULL
  ├── created_at  timestamptz
  └── updated_at  timestamptz

Decision  (open/resolved architectural and design decisions — ADR-lite)
  ├── id          uuid PK
  ├── project_id  uuid FK → projects ON DELETE CASCADE
  ├── title       text NOT NULL
  ├── description text (markdown — context, options considered)
  ├── status      text CHECK (open | decided | deferred) DEFAULT 'open'
  ├── outcome     text (nullable — the decision that was made)
  ├── rationale   text (nullable — why this outcome was chosen)
  ├── order_index int  NOT NULL
  ├── created_at  timestamptz
  └── updated_at  timestamptz

Epic
  ├── id          uuid PK
  ├── project_id  uuid FK → projects ON DELETE CASCADE
  ├── name        text NOT NULL
  ├── description text
  ├── order_index int  NOT NULL
  ├── created_at  timestamptz
  └── updated_at  timestamptz

Feature  (type = "feature" | "phase")
  ├── id                uuid PK
  ├── project_id        uuid FK → projects ON DELETE CASCADE
  ├── epic_id           uuid FK → epics ON DELETE SET NULL (nullable)
  ├── type              text CHECK (feature | phase)
  ├── name              text NOT NULL
  ├── description       text (markdown)
  ├── status            text CHECK (not_started | in_progress | completed | failed) DEFAULT 'not_started'
  ├── success_criteria  text (markdown)
  ├── testing_criteria  text (markdown)
  ├── notes             text (markdown)
  ├── order_index       int  NOT NULL
  ├── branch_name       text (nullable — linked git branch)
  ├── base_branch       text (nullable)
  ├── commit_hash       text (nullable — wrap commit)
  ├── created_at        timestamptz
  └── updated_at        timestamptz

UserStory  (optional per-feature user stories; tasks can be linked against them for traceability)
  ├── id                  uuid PK
  ├── feature_id          uuid FK → features ON DELETE CASCADE
  ├── title               text NOT NULL  (e.g. "As a user, I can reset my password")
  ├── description         text           (extended context, markdown)
  ├── acceptance_criteria text           (markdown checklist — testable done-conditions agents craft test cases against)
  ├── order_index         int  NOT NULL
  ├── created_at          timestamptz
  └── updated_at          timestamptz

Task
  ├── id             uuid PK
  ├── feature_id     uuid FK → features ON DELETE CASCADE
  ├── user_story_id  uuid FK → user_stories ON DELETE SET NULL (nullable — links task to a user story)
  ├── name           text NOT NULL
  ├── description    text
  ├── status         text CHECK (not_started | in_progress | completed | failed) DEFAULT 'not_started'
  ├── order_index    int  NOT NULL
  ├── created_at     timestamptz
  └── updated_at     timestamptz

BacklogItem  (unplanned work that surfaces during development — bugs, ideas, follow-ups, tech debt)
  ├── id          uuid PK
  ├── project_id  uuid FK → projects ON DELETE CASCADE
  ├── title       text NOT NULL
  ├── description text (markdown)
  ├── type        text CHECK (bug | feature | improvement | tech_debt | question) DEFAULT 'feature'
  ├── priority    text CHECK (low | medium | high | critical) DEFAULT 'medium'
  ├── status      text CHECK (open | in_progress | resolved | wont_fix) DEFAULT 'open'
  ├── source      text (nullable — where this came from, e.g. "testing phase 3", "code review")
  ├── feature_id  uuid FK → features ON DELETE SET NULL (nullable — links to the feature that surfaced this)
  ├── created_at  timestamptz
  └── updated_at  timestamptz

Document  (free-form narrative documentation — coding style, architecture, paradigms, patterns)
  ├── id         uuid PK
  ├── project_id uuid FK → projects ON DELETE CASCADE
  ├── type       text CHECK (coding_style | architecture | paradigm | pattern | general)
  ├── title      text NOT NULL
  ├── content    text (markdown)
  ├── tags       text[] (filterable labels, e.g. ["frontend", "api", "testing"])
  ├── created_at timestamptz
  └── updated_at timestamptz
```

### Domain Model Notes

- **Goals vs Description**: `description` is the project overview/pitch. Goals are the specific, checkable outcomes the project must deliver. Keeping them separate lets an agent list goals and verify each is addressed.
- **TechStackEntry vs Document**: Tech stack is structured (concern/choice/rationale) so agents can query "what do we use for X?" directly. A `coding_style` document is better for prose rules and conventions.
- **Decision**: Captures design choices that were actively considered. Open decisions are surfaced to agents so they don't re-solve already-resolved questions. Decided/deferred decisions provide rationale context.
- **DoD / DoR**: Stored as markdown on the project rather than a separate table. They are project-wide checklists, not individually queryable items. An agent reads them before marking a feature or project complete.
- **Project status**: Lets a user or agent understand at a glance whether a project is actively being built or archived. Useful when multiple projects exist.
- **BacklogItem**: Captures work that surfaces during development but doesn't belong in the current plan — bugs found during testing, ideas that arise mid-implementation, tech debt to address later, open questions. The optional `feature_id` link records which feature surfaced the item. Backlog is deliberately unordered (priority + status filter instead) since items arrive unpredictably. Agents can add backlog items when they notice issues without derailing the current feature plan.

---

## Repository Layout

```
project-mcp-tracker/
├── cmd/
│   ├── api/
│   │   └── main.go            # wires config → db → services → router → server
│   └── migrate/
│       └── main.go            # standalone migration runner
├── internal/
│   ├── config/
│   │   └── config.go          # env-var config struct
│   ├── domain/
│   │   ├── project.go         # Project (status, DoD, DoR), CreateProjectInput, UpdateProjectInput
│   │   ├── goal.go            # ProjectGoal, CreateGoalInput, UpdateGoalInput
│   │   ├── techstack.go       # TechStackEntry, CreateTechStackInput, UpdateTechStackInput
│   │   ├── decision.go        # Decision, DecisionStatus enum, CreateDecisionInput, ResolveDecisionInput
│   │   ├── backlog.go         # BacklogItem, BacklogType, BacklogStatus, Priority enums
│   │   ├── epic.go
│   │   ├── feature.go         # Feature, FeatureType, Status enums
│   │   ├── task.go
│   │   └── document.go
│   ├── repository/
│   │   ├── interfaces.go      # all repository interfaces
│   │   └── postgres/
│   │       ├── project.go
│   │       ├── goal.go
│   │       ├── techstack.go
│   │       ├── decision.go
│   │       ├── backlog.go
│   │       ├── epic.go
│   │       ├── feature.go
│   │       ├── task.go
│   │       └── document.go
│   ├── service/
│   │   ├── project.go
│   │   ├── goal.go
│   │   ├── techstack.go
│   │   ├── decision.go        # Resolve(ctx, id, outcome, rationale), Defer(ctx, id)
│   │   ├── backlog.go         # add items during work; promote item to Feature
│   │   ├── epic.go
│   │   ├── feature.go
│   │   ├── task.go
│   │   ├── document.go
│   │   ├── roadmap.go
│   │   ├── export.go          # markdown export (includes goals, tech stack, decisions)
│   │   └── git.go
│   └── api/
│       ├── router.go
│       ├── middleware/
│       │   ├── logging.go
│       │   ├── cors.go
│       │   ├── recover.go
│       │   └── requestid.go
│       └── handler/
│           ├── project.go
│           ├── goal.go
│           ├── techstack.go
│           ├── decision.go
│           ├── backlog.go
│           ├── epic.go
│           ├── feature.go
│           ├── task.go
│           ├── document.go
│           ├── roadmap.go
│           └── export.go
├── mcp/
│   ├── server.go
│   └── tools/
│       ├── project.go         # project + goal + tech stack + decision tools
│       ├── epic.go
│       ├── feature.go
│       ├── task.go
│       ├── document.go
│       └── export.go
├── migrations/
│   ├── 000001_create_projects.up.sql
│   ├── 000001_create_projects.down.sql
│   ├── 000002_create_goals.up.sql
│   ├── 000002_create_goals.down.sql
│   ├── 000003_create_tech_stack.up.sql
│   ├── 000003_create_tech_stack.down.sql
│   ├── 000004_create_decisions.up.sql
│   ├── 000004_create_decisions.down.sql
│   ├── 000005_create_epics.up.sql
│   ├── 000005_create_epics.down.sql
│   ├── 000006_create_features.up.sql
│   ├── 000006_create_features.down.sql
│   ├── 000007_create_tasks.up.sql
│   ├── 000007_create_tasks.down.sql
│   ├── 000008_create_backlog.up.sql
│   ├── 000008_create_backlog.down.sql
│   ├── 000009_create_documents.up.sql
│   └── 000009_create_documents.down.sql
├── docs/
│   └── PLAN.md                # this file
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── go.sum
```

---

## Coding Style & Structural Rules

These must be established before any code is written and enforced throughout.

### Layering Rules
1. **Domain** — pure Go structs and enums. Zero imports from other internal packages. No DB, no HTTP.
2. **Repository** — accepts/returns domain types. Interface defined in `repository/interfaces.go`. Postgres impl lives in `repository/postgres/`. No business logic.
3. **Service** — depends only on repository interfaces (injected). All business logic lives here. No HTTP concerns.
4. **Handler** — depends only on service interfaces (injected). Decodes request → calls service → encodes response. No business logic.
5. **MCP tools** — thin wrappers that call service layer. No direct DB access.

### General Rules
- Every exported function has a single clear responsibility.
- All functions accept a `context.Context` as the first argument.
- Errors are wrapped with `fmt.Errorf("service/feature: create: %w", err)` — `package/layer: operation: cause`.
- No `panic` outside of `main.go` startup (config/DB connection failures).
- No global state except the DI-wired dependencies in `main.go`.
- Repository interfaces allow full mock replacement for unit tests.
- Table-driven tests with `t.Run` subtests for all service and handler tests.
- Integration tests tagged with `//go:build integration` and skipped unless `TEST_DB_URL` is set.

### Naming Conventions
- Input types: `CreateXInput`, `UpdateXInput`
- Repository methods: `Create`, `GetByID`, `List`, `Update`, `Delete`
- Service methods may have richer names: `MarkTaskComplete`, `LinkBranch`, `WrapCommit`
- HTTP handlers: `handleCreateProject`, `handleGetProject`, etc. (unexported)
- Route path params use `{id}` (chi convention)

### Response Envelope
All API responses use a consistent envelope:
```json
{ "data": <payload>, "error": null }
{ "data": null, "error": { "code": "NOT_FOUND", "message": "..." } }
```

---

## Git Workflow (Metadata-Only, v1)

The tracker stores git state as metadata — the agent or user performs the actual git commands. The tracker keeps enough state that an agent can always answer "what branch should I be on and what is left to do?"

### Intended Flow

```
1. User / agent picks the next feature to work on
      → agent calls update_feature_status (in_progress)

2. Agent creates a new branch off the project's default_branch
      e.g. git checkout -b feat/add-login develop
      → agent calls link_branch { feature_id, branch_name }
      → tracker stores branch_name on the feature AND sets project.working_branch

3. Agent implements the tasks, marking each update_task_status as it goes

4. Work is complete — user reviews the diff, commits manually
      → user (or agent) calls set_commit { feature_id, commit_hash }
      → agent calls update_feature_status (completed)

5. User decides what to do next: merge locally, push, raise PR — outside the tracker's scope

6. User prompts agent to start the next feature
      → agent calls get_working_branch to confirm current branch
      → if starting fresh work, agent checks out default_branch and creates new feature branch
      → cycle repeats from step 1
```

### Key Fields

| Field | Location | Purpose |
|---|---|---|
| `project.default_branch` | Project | Base branch all feature branches are cut from (default: `main`) |
| `project.working_branch` | Project | The currently active feature branch — set when a feature branch is linked, cleared when feature completes |
| `feature.branch_name` | Feature | The branch created for this specific feature |
| `feature.base_branch` | Feature | The branch this feature was cut from (snapshot of `default_branch` at link time) |
| `feature.commit_hash` | Feature | The commit that represents the completed work on this feature |

### Rules
- `project.working_branch` is updated automatically when `link_branch` is called — it always reflects the most recently activated feature branch
- Setting a new feature to `in_progress` does **not** auto-clear another in-progress feature; the tracker supports parallel feature work
- `commit_hash` is informational; the tracker does not validate it against any real git repo

---

## Roadmap

The roadmap is a **computed, read-only view** derived from existing epics, features, and tasks — no additional data entry is required. It provides the high-level "what are we building and where are we up to" picture that is too noisy to derive from individual task lists.

### Structure

```
Project: <name>
Description: <description>
Progress: X / Y features complete  (Z%)

Epic: <epic name>
  <type badge> <feature name>  [status]  <tasks: N/M complete>  [branch: feat/...]
  <type badge> <feature name>  [status]  <tasks: N/M complete>
  ...

(Ungrouped features)
  <type badge> <feature name>  [status]  <tasks: N/M complete>
  ...
```

### Notes
- `type badge` is `[FEATURE]` or `[PHASE]`
- Task count is a computed aggregate (`completed_tasks / total_tasks`)
- Branch name is shown if one has been linked
- This endpoint does **not** include task descriptions, criteria, or notes — those live on the feature detail
- Available as both `GET /api/v1/projects/{id}/roadmap` (HTTP) and `get_roadmap` MCP tool

---

## Ordering Rules

Order is a first-class concern. Epics, features/phases, and tasks each maintain a **1-based, contiguous `order_index`** with no gaps. The service layer is responsible for keeping the sequence consistent; there is no unique constraint on `order_index` in the DB (a constraint causes mid-transaction violation errors during shifts).

### Invariants
- All list endpoints return items sorted by `order_index ASC`.
- After any mutating operation the sibling sequence is always 1..N with no gaps.
- `order_index` is re-numbered across all siblings in a single transaction (not shifted pairwise) to avoid intermediate states.

### Behaviours

| Operation | Rule |
|---|---|
| **Create without `order_index`** | Appended at the end (`max + 1`) |
| **Create with `order_index`** | Inserted at that position; all items at `>= order_index` are incremented by 1 |
| **Move (single item)** | Remove from current position, insert at target position, re-number all siblings 1..N |
| **Bulk reorder** | Client supplies the full ordered list of IDs; service validates all belong to the same parent, then reassigns `order_index` 1..N by position in that list |
| **Delete** | Items above the deleted position are decremented by 1 to close the gap |

### Why Two Reorder Endpoints?

- **Single move** (`PATCH /{id}/reorder`) — useful when an agent wants to move one item relative to others without knowing the full sibling list.
- **Bulk reorder** (`PUT /{collection}/order`) — useful when an agent has reasoned about the entire list and wants to submit the definitive ordering in one call. Safer under concurrent edits because the agent reads the current list, decides the new order, and submits it atomically.

---

## REST API Surface

### Projects
```
POST   /api/v1/projects
GET    /api/v1/projects                      # ?status=active|planning|...
GET    /api/v1/projects/{id}
PUT    /api/v1/projects/{id}
DELETE /api/v1/projects/{id}
PATCH  /api/v1/projects/{id}/status          # { "status": "active" }
GET    /api/v1/projects/{id}/roadmap         # high-level computed overview
GET    /api/v1/projects/{id}/export          # full markdown export
PATCH  /api/v1/projects/{id}/working-branch  # { "branch_name": "feat/..." }
```

### Goals
```
POST   /api/v1/projects/{projectId}/goals
GET    /api/v1/projects/{projectId}/goals
GET    /api/v1/goals/{id}
PUT    /api/v1/goals/{id}
DELETE /api/v1/goals/{id}
PATCH  /api/v1/goals/{id}/achieved           # { "achieved": true }
PATCH  /api/v1/goals/{id}/reorder            # { "order_index": 2 }
PUT    /api/v1/projects/{projectId}/goals/order   # { "ids": [...] }
```

### Tech Stack
```
POST   /api/v1/projects/{projectId}/tech-stack
GET    /api/v1/projects/{projectId}/tech-stack
GET    /api/v1/tech-stack/{id}
PUT    /api/v1/tech-stack/{id}
DELETE /api/v1/tech-stack/{id}
PATCH  /api/v1/tech-stack/{id}/reorder       # { "order_index": 2 }
PUT    /api/v1/projects/{projectId}/tech-stack/order   # { "ids": [...] }
```

### Decisions
```
POST   /api/v1/projects/{projectId}/decisions
GET    /api/v1/projects/{projectId}/decisions   # ?status=open|decided|deferred
GET    /api/v1/decisions/{id}
PUT    /api/v1/decisions/{id}
DELETE /api/v1/decisions/{id}
PATCH  /api/v1/decisions/{id}/resolve        # { "outcome": "...", "rationale": "..." }
PATCH  /api/v1/decisions/{id}/defer          # { }
PATCH  /api/v1/decisions/{id}/reopen         # { }
```

### Epics
```
POST   /api/v1/projects/{projectId}/epics                    # body may include optional "order_index"
GET    /api/v1/projects/{projectId}/epics                    # always returned ordered by order_index
GET    /api/v1/epics/{id}
PUT    /api/v1/epics/{id}
DELETE /api/v1/epics/{id}
PATCH  /api/v1/epics/{id}/reorder                           # { "order_index": 2 } — move to position
PUT    /api/v1/projects/{projectId}/epics/order             # { "ids": ["uuid1","uuid2",...] } — bulk reorder
```

### Features / Phases
```
POST   /api/v1/projects/{projectId}/features                 # body may include optional "order_index"
GET    /api/v1/projects/{projectId}/features                 # ?epic_id=&status=&type= ; ordered by order_index
GET    /api/v1/features/{id}
PUT    /api/v1/features/{id}
DELETE /api/v1/features/{id}
PATCH  /api/v1/features/{id}/status                         # { "status": "in_progress" }
PATCH  /api/v1/features/{id}/branch                         # { "branch_name": "feat/...", "base_branch": "main" }
PATCH  /api/v1/features/{id}/commit                         # { "commit_hash": "abc123" }
PATCH  /api/v1/features/{id}/reorder                        # { "order_index": 3 } — move to position
PUT    /api/v1/projects/{projectId}/features/order          # { "ids": ["uuid1","uuid2",...] } — bulk reorder
```

### Tasks
```
POST   /api/v1/features/{featureId}/tasks                    # body may include optional "order_index"
GET    /api/v1/features/{featureId}/tasks                    # always returned ordered by order_index
GET    /api/v1/tasks/{id}
PUT    /api/v1/tasks/{id}
DELETE /api/v1/tasks/{id}
PATCH  /api/v1/tasks/{id}/status                            # { "status": "completed" }
PATCH  /api/v1/tasks/{id}/reorder                           # { "order_index": 3 } — move to position
PUT    /api/v1/features/{featureId}/tasks/order             # { "ids": ["uuid1","uuid2",...] } — bulk reorder
```

### Backlog
```
POST   /api/v1/projects/{projectId}/backlog
GET    /api/v1/projects/{projectId}/backlog            # ?status=open&type=bug&priority=high
GET    /api/v1/backlog/{id}
PUT    /api/v1/backlog/{id}
DELETE /api/v1/backlog/{id}
PATCH  /api/v1/backlog/{id}/status                    # { "status": "resolved" }
POST   /api/v1/backlog/{id}/promote                   # promote to Feature — returns new feature ID
```

### Documents
```
POST   /api/v1/projects/{projectId}/documents
GET    /api/v1/projects/{projectId}/documents          # ?type=coding_style&tag=frontend
GET    /api/v1/documents/{id}
PUT    /api/v1/documents/{id}
DELETE /api/v1/documents/{id}
```

---

## MCP Tool Surface

The MCP server runs alongside (or instead of) the HTTP server and exposes these tools to agents:

| Tool Name | Description |
|---|---|
| `list_projects` | List all projects; filterable by status |
| `get_project` | Get project by ID — includes status, DoD, DoR, working branch, and summary counts |
| `get_roadmap` | High-level project view: epics → features with status, task counts, branches |
| `get_working_branch` | Get the currently active working branch for a project |
| `set_working_branch` | Set the active working branch on a project |
| **— Project context —** | |
| `list_goals` | List all goals for a project; shows achieved/pending |
| `mark_goal_achieved` | Mark a goal as achieved |
| `list_tech_stack` | List all tech stack entries for a project; agents call this before making technology recommendations |
| `list_decisions` | List decisions for a project; filterable by status=open to surface unresolved questions |
| `resolve_decision` | Record the outcome and rationale for an open decision |
| `defer_decision` | Mark a decision as deferred |
| **— Work tracking —** | |
| `get_feature` | Get feature with full task list, criteria, notes, branch info |
| `list_features` | List features for a project; filterable by status/type/epic; ordered |
| `get_task` | Get a single task |
| `list_tasks` | List tasks for a feature; ordered |
| `update_task_status` | Mark a task not_started/in_progress/completed/failed |
| `update_feature_status` | Mark a feature status |
| `move_epic` | Move a single epic to a target position |
| `reorder_epics` | Submit full desired order of epics as an ordered list of IDs |
| `move_feature` | Move a single feature/phase to a target position |
| `reorder_features` | Submit full desired order of features as an ordered list of IDs |
| `move_task` | Move a single task to a target position |
| `reorder_tasks` | Submit full desired order of tasks as an ordered list of IDs |
| `link_branch` | Associate a git branch with a feature; also updates project working_branch |
| `set_commit` | Store a wrap commit hash on a feature |
| **— Backlog —** | |
| `list_backlog` | List backlog items; filterable by status/type/priority; agents use this to surface open bugs and follow-ups |
| `add_backlog_item` | Add a backlog item (bug, idea, tech debt, question) — agents can call mid-task without disrupting the plan |
| `update_backlog_status` | Mark an item resolved, in_progress, or wont_fix |
| `promote_backlog_to_feature` | Promote a backlog item into a full Feature and return the new feature ID |
| **— Documentation —** | |
| `list_documents` | List documents for a project; filterable by type and tags |
| `get_document` | Get full document content |
| `search_documents` | Full-text search across document content |
| `export_project` | Return the full project as a markdown string |

---

## Implementation Sequence

### Phase 0 — Scaffolding & Tooling
> Establish the skeleton before any domain logic is written.

- [x] **0.1** — Initialise go module (`go mod init github.com/karlf/project-mcp-tracker`)
- [x] **0.2** — Create directory structure as per repository layout above
- [x] **0.3** — Write `Makefile` with targets: `build`, `test`, `test-integration`, `lint`, `migrate-up`, `migrate-down`, `docker-build`
- [x] **0.4** — Write `docker-compose.yml` (postgres + api services)
- [x] **0.5** — Write `Dockerfile` (multi-stage: build stage → minimal runtime image)
- [x] **0.6** — Add `.env.example` and `.gitignore`
- [x] **0.7** — Wire `golangci-lint` config (`.golangci.yml`) with `errcheck`, `govet`, `staticcheck`, `revive`

### Phase 1 — Config & Database Connection
> Boot sequence: load config, connect to DB, run migrations.

- [x] **1.1** — `internal/config/config.go`: define `Config` struct with env tags (`DB_URL`, `PORT`, `LOG_LEVEL`, `ENV`)
- [x] **1.2** — `cmd/api/main.go`: load config, initialise `pgx` pool, defer close
- [x] **1.3** — Embed `migrations/` directory with `//go:embed`
- [x] **1.4** — `cmd/migrate/main.go`: standalone binary that runs `migrate up` / `migrate down N`
- [x] **1.5** — `cmd/api/main.go`: call migrate on startup (dev) or gate behind flag (prod)
- [x] **1.6** — Write all SQL migration files (up + down) for all 9 tables (projects, goals, tech_stack, decisions, epics, features, tasks, backlog, documents); include indexes on all FK columns and on `(project_id, order_index)` for ordered tables; backlog gets indexes on `(project_id, status)` and `(project_id, priority)`
- [x] **1.7** — Write `internal/repository/postgres/db.go`: helper for `pgxpool.New` + ping

### Phase 2 — Domain Types
> Pure structs, no logic, no dependencies.

- [x] **2.1** — `internal/domain/project.go`: `Project` (add `Status`, `DefinitionOfDone`, `DefinitionOfReady`), `ProjectStatus` enum with `Valid()`, `CreateProjectInput`, `UpdateProjectInput`
- [x] **2.2** — `internal/domain/goal.go`: `ProjectGoal`, `CreateGoalInput`, `UpdateGoalInput`
- [x] **2.3** — `internal/domain/techstack.go`: `TechStackEntry`, `CreateTechStackInput`, `UpdateTechStackInput`
- [x] **2.4** — `internal/domain/decision.go`: `Decision`, `DecisionStatus` enum (`open | decided | deferred`) with `Valid()`, `CreateDecisionInput`, `ResolveDecisionInput`
- [x] **2.5** — `internal/domain/backlog.go`: `BacklogItem`, `BacklogType` enum (bug/feature/improvement/tech_debt/question), `BacklogStatus` enum, `Priority` enum, `CreateBacklogInput`, `UpdateBacklogInput`
- [x] **2.6** — `internal/domain/epic.go`: `Epic`, `CreateEpicInput`, `UpdateEpicInput`
- [x] **2.7** — `internal/domain/feature.go`: `FeatureType` and `Status` string enums with `Valid()`, `Feature`, `CreateFeatureInput`, `UpdateFeatureInput`
- [x] **2.8** — `internal/domain/task.go`: `Task`, `CreateTaskInput`, `UpdateTaskInput`
- [x] **2.9** — `internal/domain/document.go`: `DocumentType` enum, `Document`, `CreateDocumentInput`, `UpdateDocumentInput`

### Phase 3 — Repository Interfaces & Postgres Implementations
> Data access layer; fully unit-testable via interface mocking.

- [x] **3.1** — `internal/repository/interfaces.go`: define all 9 repository interfaces; orderable repos (`GoalRepository`, `TechStackRepository`, `EpicRepository`, `FeatureRepository`, `TaskRepository`) all expose `Move(ctx, id, targetIndex)` and `BulkReorder(ctx, parentID, orderedIDs []uuid.UUID)`
- [x] **3.2** — `internal/repository/postgres/project.go`: `ProjectRepository` (Create, GetByID, List, Update, Delete, UpdateStatus, UpdateWorkingBranch)
- [x] **3.3** — `internal/repository/postgres/goal.go`: `GoalRepository` (Create, GetByID, ListByProject, Update, Delete, MarkAchieved, Move, BulkReorder); Create shifts siblings; Delete closes gap
- [x] **3.4** — `internal/repository/postgres/techstack.go`: `TechStackRepository` (Create, GetByID, ListByProject, Update, Delete, Move, BulkReorder)
- [x] **3.5** — `internal/repository/postgres/decision.go`: `DecisionRepository` (Create, GetByID, ListByProject, Update, Delete, UpdateStatus); `ListByProject` accepts optional status filter
- [x] **3.5b** — `internal/repository/postgres/backlog.go`: `BacklogRepository` (Create, GetByID, ListByProject, Update, Delete, UpdateStatus); `ListByProject` accepts `status`, `type`, `priority` filters; no ordering (backlog is priority-sorted, not position-ordered)
- [x] **3.6** — `internal/repository/postgres/epic.go`: `EpicRepository` (Create, GetByID, ListByProject, Update, Delete, Move, BulkReorder)
- [x] **3.7** — `internal/repository/postgres/feature.go`: `FeatureRepository` with `UpdateStatus`, `UpdateBranch`, `UpdateCommit`, `Move`, `BulkReorder`
- [x] **3.8** — `internal/repository/postgres/task.go`: `TaskRepository` with `UpdateStatus`, `Move`, `BulkReorder`
- [x] **3.9** — `internal/repository/postgres/document.go`: `DocumentRepository` with `ListByProject` (type/tag filters), `Search(ctx, projectID, query)`
- [x] **3.10** — Integration tests for all repositories including ordering invariants (`//go:build integration`)

### Phase 4 — Service Layer
> Business logic; depends on repository interfaces only.

- [x] **4.1** — `internal/service/project.go`: `ProjectService`; derived fields (feature count, completion %); `SetWorkingBranch`, `GetWorkingBranch`, `UpdateStatus`
- [x] **4.2** — `internal/service/goal.go`: `GoalService`; enforce project membership; `MarkAchieved`; `Move` and `BulkReorder`
- [x] **4.3** — `internal/service/techstack.go`: `TechStackService`; enforce project membership; `Move` and `BulkReorder`
- [x] **4.4** — `internal/service/decision.go`: `DecisionService`; `Resolve(ctx, id, outcome, rationale)` transitions open → decided; `Defer` transitions open → deferred; `Reopen` transitions decided/deferred → open; enforce project membership
- [x] **4.4b** — `internal/service/backlog.go`: `BacklogService`; `Add` (captures item with optional link to a feature); `UpdateStatus`; `Promote(ctx, id)` creates a Feature from the backlog item, links them, and marks item resolved — returns new feature ID
- [x] **4.5** — `internal/service/epic.go`: `EpicService`; enforce project membership; `Move` validates 1..N range; `BulkReorder` validates all IDs belong to project
- [x] **4.6** — `internal/service/feature.go`: `FeatureService`; validate status transitions; enforce project/epic membership; `Move` and `BulkReorder` scoped to project
- [x] **4.7** — `internal/service/task.go`: `TaskService`; validate status transitions; `Move` and `BulkReorder` scoped to feature
- [x] **4.8** — `internal/service/document.go`: `DocumentService`; type/tag filtering, search delegation
- [x] **4.9** — `internal/service/roadmap.go`: `RoadmapService`; aggregate goals + epics → features with computed task counts and branch state into `RoadmapView`
- [x] **4.10** — `internal/service/export.go`: `ExportService`; markdown template includes goals, tech stack, decisions, epics, features, tasks, documents
- [x] **4.11** — `internal/service/git.go`: `GitService`; `LinkBranch` updates both feature and `project.working_branch`; `SetCommit`
- [x] **4.12** — Unit tests for all services using mock repositories (table-driven)

### Phase 5 — HTTP API Layer
> Chi router, handlers, middleware.

- [x] **5.1** — `internal/api/middleware/logging.go`: structured request/response logging (method, path, status, duration)
- [x] **5.2** — `internal/api/middleware/recover.go`: recover from panics, return 500
- [x] **5.3** — `internal/api/middleware/requestid.go`: inject `X-Request-ID` header
- [x] **5.4** — `internal/api/middleware/cors.go`: configurable CORS (origin from config)
- [x] **5.5** — `internal/api/router.go`: mount all sub-routers under `/api/v1`, attach middleware stack
- [x] **5.6** — `internal/api/handler/response.go`: shared `writeJSON`, `writeError`, `bindJSON` helpers
- [x] **5.7** — `internal/api/handler/project.go`: CRUD + `PATCH /status` + `PATCH /working-branch`
- [x] **5.8** — `internal/api/handler/goal.go`: CRUD + `PATCH /{id}/achieved` + `PATCH /{id}/reorder` + `PUT /order`
- [x] **5.9** — `internal/api/handler/techstack.go`: CRUD + `PATCH /{id}/reorder` + `PUT /order`
- [x] **5.10** — `internal/api/handler/decision.go`: CRUD + `PATCH /{id}/resolve` + `PATCH /{id}/defer` + `PATCH /{id}/reopen`; list accepts `?status=` filter
- [x] **5.11** — `internal/api/handler/epic.go`: CRUD + `PATCH /reorder` + `PUT /order`
- [x] **5.12** — `internal/api/handler/feature.go`: CRUD + status/branch/commit PATCH + `PATCH /reorder` + `PUT /order`
- [x] **5.13** — `internal/api/handler/task.go`: CRUD + status PATCH + `PATCH /reorder` + `PUT /order`
- [x] **5.13b** — `internal/api/handler/backlog.go`: CRUD + `PATCH /{id}/status` + `POST /{id}/promote`; list accepts `?status=`, `?type=`, `?priority=` filters
- [x] **5.14** — `internal/api/handler/document.go`: CRUD with `?type=` and `?tag=` query param filtering
- [x] **5.15** — `internal/api/handler/roadmap.go`: `GET /projects/{id}/roadmap`
- [x] **5.16** — `internal/api/handler/export.go`: `GET /projects/{id}/export`
- [x] **5.17** — Handler unit tests using `httptest` and mock services (table-driven)

### Phase 6 — MCP Server
> Exposes the service layer as MCP tools consumable by coding agents.

- [x] **6.1** — Add `mark3labs/mcp-go` dependency
- [x] **6.2** — `mcp/server.go`: initialise MCP server, register all tools, start server (stdio or SSE transport)
- [x] **6.3** — `mcp/tools/project.go`: `list_projects`, `get_project`, `get_roadmap`, `get_working_branch`, `set_working_branch`; `list_goals`, `mark_goal_achieved`; `list_tech_stack`; `list_decisions`, `resolve_decision`, `defer_decision`; `move_epic`, `reorder_epics` tools
- [x] **6.4** — `mcp/tools/feature.go`: `get_feature`, `list_features`, `update_feature_status`, `link_branch`, `set_commit`, `move_feature`, `reorder_features` tools
- [x] **6.5** — `mcp/tools/task.go`: `get_task`, `list_tasks`, `update_task_status`, `move_task`, `reorder_tasks` tools
- [x] **6.5b** — `mcp/tools/backlog.go`: `list_backlog`, `add_backlog_item`, `update_backlog_status`, `promote_backlog_to_feature` tools
- [x] **6.6** — `mcp/tools/document.go`: `list_documents`, `get_document`, `search_documents` tools
- [x] **6.7** — `mcp/tools/export.go`: `export_project` tool
- [x] **6.8** — Wire MCP server startup into `cmd/api/main.go` (run concurrently via goroutine with errgroup)
- [x] **6.9** — Unit tests for MCP tool handlers using mock services (`mcp/tools/project_test.go`)

### Phase 7 — Export Service (Markdown)
> Renders a project and all its contents to a `.md` document.

- [x] **7.1** — Design markdown template covering: project metadata, epics, features (with type badge, status, criteria, notes, branch info), tasks (with status checkboxes), documents by type
- [x] **7.2** — Implement `ExportService.ExportProject(ctx, projectID)` using strings.Builder (covers all sections)
- [x] **7.3** — `GET /api/v1/projects/{id}/export` returns markdown as JSON string; handler in `project.go`
- [x] **7.4** — `export_project` MCP tool returns markdown string
- [x] **7.5** — Unit tests for template rendering (`internal/service/export_test.go`)

### Phase 8 — Docker & Deployment
> Single image, minimal surface.

- [x] **8.1** — `Dockerfile`: multi-stage — `golang:1.26-alpine` build stage → `alpine:3.20` runtime stage; binary only (migrations embedded via go:embed); exposes 8080 + 8081
- [x] **8.2** — `docker-compose.yml`: `postgres:16-alpine` + `api` service; healthcheck on postgres, depends_on with condition; MCP port 8081 exposed
- [x] **8.3** — Health check endpoint `GET /health` returning `{"status":"ok","db":"ok"}`
- [x] **8.4** — `README.md`: full setup guide, all make targets, API surface, MCP tools, architecture
- [x] **8.5** — Validate container starts clean: `podman build` succeeds; `make docker-up` starts postgres + api with auto-migrate on boot

### Phase 9 — Review & Hardening
> Before shipping.

- [x] **9.1** — Run `golangci-lint` and resolve all warnings
- [x] **9.2** — Audit all handler inputs for validation coverage (required fields, enum values, UUID format)
- [x] **9.3** — Verify all DB queries use parameterised inputs (no string concatenation)
- [x] **9.4** — Confirm `pgxpool` is used everywhere (not single connections) for concurrency safety
- [x] **9.5** — Review context propagation — every DB call should respect `ctx.Done()`
- [x] **9.6** — Add `LIMIT` clauses to all list queries and accept `?limit=&offset=` query params
- [x] **9.7** — Write a smoke test script (`scripts/smoke_test.sh`) that exercises the full API surface
- [x] **9.8** — Add OpenAPI 3.0 spec with Swagger UI served at `/docs/` on startup

---

### Phase 10 — Dependency Graph

Explicit, typed dependency links between features and between tasks. A graph service builds an in-memory directed graph from those links and exposes: topological ordering (implementation sequence), independent-set partitioning (parallel-safe agent assignment), and per-feature complexity signals (bottleneck detection, decomposition hints).

**Design decisions:**
- Two join tables: `feature_dependencies(from, to, kind)` and `task_dependencies(from, to, kind)`. `kind` is `"blocks"` or `"relates_to"`.
- Graph algorithms run in-memory in Go (hand-rolled Kahn's BFS + DFS cycle detection + greedy graph colouring). No external graph DB — project scale is hundreds of nodes.
- **Auto-linking is agent-driven**: agents call the dependency API after completing work, or before starting work when reading a task, to establish links. The backend stores and queries explicit edges only; inference stays in the agent layer.
- Frontend visualisation is a natural next step — the `GET /projects/{id}/graph` endpoint returns a node/edge adjacency list ready for D3/Cytoscape rendering.

**Tasks:**
- [x] **10.1** — Migrations: `feature_dependencies` and `task_dependencies` tables
- [x] **10.2** — Domain types: `FeatureDependency`, `TaskDependency`, `FeatureGraph`, `TopologicalOrder`, `IndependentSet`, `ComplexityReport`
- [x] **10.3** — Repository interfaces: `FeatureDependencyRepository`, `TaskDependencyRepository`
- [x] **10.4** — Postgres implementations for both repos
- [x] **10.5** — `DependencyService`: CRUD + `GetProjectGraph`, `GetTopologicalOrder`, `GetIndependentSets`, `GetComplexityReport`
- [x] **10.6** — Graph algorithms unit tests (9 tests covering linear/diamond/cycle/no-edge cases)
- [x] **10.7** — HTTP handler: feature dep routes (list/add/remove + complexity), task dep routes (list/add/remove), project graph routes (graph/order/independent-sets)
- [x] **10.8** — MCP tools: 11 tools covering all graph operations
- [x] **10.9** — Wire up repos, service, handler in `main.go` and `router.go`
- [x] **10.10** — Add dependency graph routes and schemas to OpenAPI spec
- [x] **10.11** — Add smoke test coverage for dependency graph endpoints
- [x] **10.12** — Connected-component grouping → flags clusters that span epic boundaries with actionable suggestions
- [x] **10.13** — Scope field on features + `get_scope_conflicts` MCP tool + `GET /projects/{id}/graph/scope-conflicts` REST endpoint (resolved as G4)

---

### Phase 11 — Feature Readiness & Gap Tracking

**Feature readiness** answers the agent's question "can I start this now?" — it checks whether all features that block a given feature are already completed, and returns a structured list of incomplete blockers. This is the key primitive for safe subagent dispatch.

**Gap tracking** gives agents and users a first-class place to record identified shortcomings, unknowns, or risks during project scoping or implementation. Gaps are project-scoped, typed by kind and priority, carry a lifecycle (open → acknowledged → resolved / wont_fix), and can be linked to any work item (feature, task, user story, epic).

**Design decisions:**
- Readiness is status-aware: a blocker is only considered cleared when its status is `"completed"`. `"in_progress"` or `"failed"` features still block.
- Gaps are agent-first: the `source` field distinguishes agent-identified gaps from user-reported ones and those derived from graph analysis.
- Gaps link optionally via nullable FKs with `ON DELETE SET NULL` so deleting a feature/task never silently removes the gap record — the gap stays open and unlinked for triage.
- No order_index on gaps — they are sorted by priority (desc) then created_at (desc).

**Identified gaps in the system (tracked here for prioritisation):**

| # | Gap | Kind | Priority | Status |
|---|-----|------|----------|--------|
| G1 | No "can I start this?" endpoint — agents must load full graph and reason | dependency | high | resolved (Phase 11) |
| G2 | Dependency graph ignores feature status — completed blockers still appear as blockers | dependency | high | resolved (Phase 11) |
| G3 | No conflict-detection endpoint for inserting a new feature (would it create cycles or block critical paths?) | scope | medium | resolved — `POST /projects/{id}/graph/check` + `check_proposed_dependencies` MCP tool |
| G4 | Scope-field missing on features — implicit coupling (same module/table) is invisible to the graph | technical | medium | resolved — `scope` column on features; `GET /projects/{id}/graph/scope-conflicts` + `get_scope_conflicts` MCP tool |
| G5 | No atomic project-init — creating a project requires 5–8 serial tool calls with no rollback if one fails | process | high | resolved — use `scaffold_project` |
| G6 | No `batch_create_user_stories` — inconsistent with batch_create_features / batch_create_tasks | scope | medium | resolved — `batch_create_user_stories` added |
| G7 | No batch create for goals, tech stack entries, decisions, epics — scoping requires many serial round-trips | process | high | resolved — `batch_create_goals/epics/decisions/tech_stack` added |
| G8 | `create_decision` / `update_decision` lose structure — options[], outcome, status dropped from MCP tool | technical | high | resolved — outcome + rationale exposed; auto-resolves if outcome set |
| G9 | No "scaffold project from outline" tool — bootstrapping a full project plan takes 20+ tool calls | process | critical | resolved — `scaffold_project` tool added |
| G10 | Export is read-only — agent can read PLAN.md export but cannot import/bootstrap a project from one | scope | medium | won't implement — agent reads the markdown and calls scaffold_project/batch tools directly; parser-based import is fragile and redundant |
| G11 | No search/find tools — list_features requires project_id; cross-project or name-based lookup is N+1 | technical | low | resolved — `find_features` + `find_tasks` MCP tools + `GET /features/search` + `GET /tasks/search` REST endpoints |
| G12 | No `update_gap` link fields in MCP — agent can create a gap but cannot later link it to a feature/task | process | medium | resolved — link fields already present in `update_gap` |

**Tasks:**
- [x] **11.1** — `GetFeatureReadiness` service method: lists incomplete blockers, returns `ready` bool
- [x] **11.2** — `GET /features/{id}/ready` endpoint + `get_feature_readiness` MCP tool
- [x] **11.3** — Feature readiness schemas added to OpenAPI spec
- [x] **11.4** — Migration: `gaps` table with kind/status/priority/source + optional FK links to feature/task/user_story/epic
- [x] **11.5** — Domain types: `Gap`, `GapKind`, `GapStatus`, `GapPriority`, `GapFilter`, `CreateGapInput`, `UpdateGapInput`
- [x] **11.6** — `GapRepository` interface + Postgres implementation (dynamic filter query, priority-desc ordering)
- [x] **11.7** — `GapService` with Create, GetByID, ListByProject, Update, Delete, Acknowledge, Resolve
- [x] **11.8** — HTTP handler: nested `POST/GET /projects/{id}/gaps`, standalone `GET/PUT/DELETE/PATCH /gaps/{id}`
- [x] **11.9** — MCP tools: `create_gap`, `list_gaps`, `get_gap`, `update_gap`, `delete_gap`, `acknowledge_gap`, `resolve_gap`
- [x] **11.10** — OpenAPI schemas and paths for gaps
- [x] **11.11** — Smoke test coverage for feature readiness and gap lifecycle
- [x] **11.12** — `POST /projects/{id}/graph/check` + `check_proposed_dependencies` MCP tool — simulates proposed edges, reports cycles, depth increase, new bottlenecks (addresses G3)
- [x] **11.13** — `scope` field on features for implicit coupling detection (resolved as G4)

---

### Phase 12 — MCP Tool Completeness & Agent Scoping

Fix structural gaps in the MCP tool layer that block agents from efficiently scoping and initialising projects. Prioritised by impact on the scoping workflow.

**Tasks:**
- [x] **12.1** — Fix `mcp.WithArray` missing `mcp.WithStringItems()` causing "Unhandled node type: array" (G5 adjacent — affects reorder tools)
- [x] **12.2** — Add missing CRUD tools: `create/update/delete_project`, `create/update/delete_goal`, `create/update/delete_tech_stack_entry`, `create/update/delete_decision`, `create/update/delete/get/list_epic`, `create/update/delete_feature`, `create/update/delete_task`
- [x] **12.3** — Add `batch_create_features` and `batch_create_tasks` tools (accepts JSON array string)
- [x] **12.4** — Fix `create_decision` / `update_decision` to expose `outcome` and `rationale`; auto-calls `Resolve()` when outcome provided (G8)
- [x] **12.5** — Add `batch_create_goals`, `batch_create_tech_stack`, `batch_create_decisions`, `batch_create_epics`, `batch_create_user_stories` (G6, G7)
- [x] **12.6** — Add `scaffold_project` tool: single JSON call creates project + goals + tech stack + decisions + epics + features; returns all IDs (G9)
- [x] **12.7** — `update_gap` already exposes link fields (`feature_id`, `task_id`, `user_story_id`, `epic_id`) in MCP tool (G12)
- [x] **12.8** — `find_features` + `find_tasks` MCP tools; `GET /features/search?q=&project_id=` + `GET /tasks/search?q=&project_id=` REST endpoints; optional project_id for cross-project search (G11)
- [x] **12.9** — Won't implement — agent reads markdown and calls scaffold_project/batch tools directly (G10)

---

### Phase 13 — Agent Experience Improvements

Incremental improvements surfaced by agent-in-the-loop testing. Each item reduces friction in a real agentic coding session. Items are ordered by implementation complexity (low → high); tackle them individually.

**13.1 — Bulk task status update**
- [x] Add `BulkUpdateStatus(ctx, ids []uuid.UUID, status TaskStatus) ([]*Task, error)` to `TaskService` and `TaskRepository`
- [x] Postgres: `UPDATE tasks SET status=$1, updated_at=now() WHERE id = ANY($2) RETURNING ...`
- [x] REST: `PATCH /tasks/status` with body `{ "ids": [...], "status": "completed" }`
- [x] MCP tool: `bulk_update_task_status(ids[], status)` — returns updated tasks
- [x] Handler tests

**13.2 — Testing criteria on tasks**
- [x] Migration: add `testing_criteria TEXT NOT NULL DEFAULT ''` to `tasks`
- [x] Add `TestingCriteria string` to `domain.Task`, `CreateTaskInput`, `UpdateTaskInput`
- [x] Update `taskColumns` constant in postgres repo + scan + insert + update queries
- [x] Expose in REST handler (passes through `UpdateTaskInput`)
- [x] Expose in MCP `create_task` + `update_task` tools (add `testing_criteria` string param)

**13.3 — Timestamps on export**
- [x] Update `ExportService` to render `created_at` on features and `updated_at` on tasks when non-zero
- [x] Format: `*Created: YYYY-MM-DD*` on feature headers; `— *Updated: YYYY-MM-DD*` appended to task lines
- [x] Extracted `writeTaskLine` helper to DRY all three task-writing sites

**13.4 — Duplicate project name warning**
- [x] Add `ExistsByName(ctx context.Context, name string) (bool, error)` to `ProjectRepository` interface and Postgres impl
- [x] Add `ErrDuplicateProjectName` sentinel to `service/errors.go`
- [x] `ProjectService.Create` calls `ExistsByName` before insert; returns sentinel on duplicate
- [x] `handler/errors.go` maps `ErrDuplicateProjectName` → HTTP 409
- [x] Unit tests: mock returns true, verify sentinel is surfaced; mock name-check error; happy path

**13.5 — Epic status field**
- [x] Migration: add `status TEXT NOT NULL DEFAULT 'not_started'` + check constraint to `epics`
- [x] Domain: `EpicStatus` type + constants + `Valid()`, `Status EpicStatus` on `Epic`, `Status *EpicStatus` on inputs, `UpdateEpicStatusInput`
- [x] Update `epicColumns`, scan, insert (`COALESCE` default), update queries in postgres repo
- [x] Add `UpdateStatus(ctx, id, status) (*Epic, error)` to `EpicRepository` + Postgres impl
- [x] Add `UpdateStatus` to `EpicService` with status validation
- [x] REST: `PATCH /epics/{id}/status` endpoint
- [x] MCP tool: `update_epic_status(epic_id, status)` tool; `create_epic` + `update_epic` accept optional `status` param
- [x] Handler + service tests

---

## Open Decisions (to confirm before Phase 0)

1. ~~**MCP transport**~~: **Resolved — SSE default, configurable via `MCP_TRANSPORT=stdio|sse`.** SSE is the default because it works in containers and supports multiple concurrent agents. Switch to `stdio` for local Claude Desktop use.
2. **Authentication**: For local use, no auth initially. For cloud deployment, a simple API-key header middleware should be added in Phase 9 or as Phase 10. Worth scaffolding the middleware slot now even if it's a passthrough.
3. ~~**Git operations**~~: **Resolved — metadata only** for v1. The agent creates branches and commits; the tracker stores `branch_name`, `base_branch`, `commit_hash`, and `project.working_branch`. Real `git` shell-out is a future phase.
4. ~~**Order of MCP vs HTTP**~~: **Resolved — both start concurrently** in separate `errgroup` goroutines within the same process. HTTP on `:8080`, MCP on `:8081`. The service layer is fully initialized before either server starts, so order is irrelevant.

---

### Phase 14 — Real-time Push Infrastructure

Adds a WebSocket endpoint to the Go API that broadcasts live mutations to connected frontend clients using Postgres `LISTEN/NOTIFY`. Agents and the REST API both trigger notifications; the frontend receives typed events and updates its UI without polling.

**Design decisions:**
- Postgres triggers call `pg_notify('tracker_events', <json payload>)` on INSERT/UPDATE/DELETE for the five main tables (projects, features, tasks, backlog, epics). Payload is `{ "table": "tasks", "action": "update", "id": "<uuid>", "project_id": "<uuid>" }`.
- A single persistent `pgx.Conn` (not pool) runs `LISTEN tracker_events` and fans out received notifications to an in-memory hub.
- The hub keeps one channel per WebSocket connection; when a notification arrives the hub broadcasts to all channels currently subscribed to that `project_id`.
- The WebSocket endpoint is `GET /api/v1/ws?project_id={id}` — the frontend connects once per active project view. No auth in v1 (matches REST policy).
- Messages to the client are JSON: `{ "event": "task.updated", "id": "<uuid>", "project_id": "<uuid>" }`. The frontend reacts by re-fetching the affected resource, keeping the broadcast payload minimal (no full entity in the wire message).
- The notifier goroutine and hub run inside the same `errgroup` as the HTTP and MCP servers so clean shutdown is guaranteed.

**Repository layout additions:**
```
internal/
└── realtime/
    ├── hub.go          # Hub: register/unregister connections, fan-out by project_id
    ├── notifier.go     # pgx LISTEN loop → publishes to hub
    └── handler.go      # WebSocket HTTP upgrade handler (uses gorilla/websocket)
```

**Tasks:**
- [x] **14.1** — Migration: add `tracker_events` notify trigger function + triggers on `projects`, `epics`, `features`, `tasks`, `backlog_items` tables (INSERT/UPDATE/DELETE each). Payload JSON: `table`, `action`, `id`, `project_id`.
- [x] **14.2** — `internal/realtime/hub.go`: `Hub` struct with `Subscribe(projectID, ch)`, `Unsubscribe(ch)`, `Broadcast(event Event)`, `Run(ctx)` loop (select over register/unregister/broadcast channels). One goroutine per hub.
- [x] **14.3** — `internal/realtime/notifier.go`: `Notifier` that acquires a dedicated `pgx.Conn` (not from the pool), calls `LISTEN tracker_events`, loops on `conn.WaitForNotification(ctx)`, parses JSON payload, calls `hub.Broadcast`. Exits cleanly when `ctx` is cancelled.
- [x] **14.4** — `internal/realtime/handler.go`: `WebSocketHandler` — upgrades HTTP to WebSocket via `gorilla/websocket`, registers a buffered channel with hub keyed by `project_id` query param, writes incoming hub events as JSON to the socket, handles client disconnect/unregister.
- [x] **14.5** — Wire `Hub`, `Notifier`, and `WebSocketHandler` into `cmd/api/main.go` — start hub and notifier as `errgroup` goroutines; mount `GET /api/v1/ws` in router (no auth middleware for v1).
- [x] **14.6** — Unit tests for `Hub`: table-driven tests covering subscribe, unsubscribe, broadcast to single subscriber, broadcast to multiple subscribers with different project filters, broadcast with no subscribers (no panic).
- [x] **14.7** — Unit tests for `WebSocketHandler` using `httptest` + `gorilla/websocket` test dialer: connects, receives a broadcast event, disconnects cleanly.
- [x] **14.8** — Add `gorilla/websocket` to `go.mod`; add `GET /api/v1/ws` to CORS allowed origins in middleware config.
- [x] **14.9** — Update `docker-compose.yml` and `Dockerfile` to document the WebSocket port (same `:8080` — no separate port needed, HTTP upgrade is in-band).
- [x] **14.10** — Add WebSocket connection to OpenAPI spec as a separate `asyncapi`-style comment block (no formal AsyncAPI tooling — a markdown section in `README.md` is sufficient).
- [x] **14.11** — Smoke test extension: `scripts/smoke_test.sh` — add a brief `websocat` or `wscat` ping to verify the WS endpoint upgrades cleanly.

---

### Phase 15 — Frontend Application

A React single-page application served as static files from the Go API container (production) and via Vite dev server (development). It provides a full visual interface for tracking project plans in real time as agents work on them, with export/import, manual editing, and a rich dependency graph view.

**Design decisions:**
- **Framework**: React 18 + TypeScript + Vite. SPA with React Router v6 for client-side routing.
- **Styling**: Tailwind CSS v3 + shadcn/ui component library (Radix UI primitives). JetBrains Mono as the sole typeface (loaded via `@fontsource/jetbrains-mono`). Light/dark mode via Tailwind `darkMode: 'class'` + a `ThemeProvider` context that persists choice to `localStorage`.
- **Data fetching**: TanStack Query (React Query) v5 — automatic caching, background refetch, and optimistic updates. All API calls go through a typed `apiClient` (thin `fetch` wrapper with base URL from env).
- **Real-time**: A `useWebSocket` hook connects to `GET /api/v1/ws?project_id={id}` once per project view. On event receipt it calls `queryClient.invalidateQueries` for the affected resource — keeping WebSocket logic decoupled from UI components.
- **Graph visualisation**: React Flow v12 — purpose-built for node/edge diagrams in React, supports custom nodes, layout via `dagre`, zoom/pan, and export to PNG/SVG. Used for the dependency graph view.
- **State**: TanStack Query is the primary server-state store. Minimal client state (selected project, theme, sidebar open/closed) lives in Zustand.
- **Testing**: Vitest + React Testing Library for component unit tests (each component file has a co-located `*.test.tsx`). Playwright for end-to-end tests that spin up the full Docker stack.
- **Serving**: Vite builds to `web/dist/`. The Go server detects if `WEB_DIST_DIR` env var is set and serves the directory as a SPA (all 404s → `index.html`) under `/`. The Docker image copies `web/dist/` into the runtime stage.
- **Component rules**: Every component lives in its own `.tsx` file. Components have a single visual responsibility. Shared styling lives in Tailwind `cn()` utility + shadcn variants — never inline style objects. No component exceeds ~150 lines; complex components are split into sub-components in the same directory.

**Repository layout additions:**
```
web/
├── src/
│   ├── components/
│   │   ├── ui/                    # re-exported / lightly extended shadcn primitives
│   │   │   ├── Button.tsx
│   │   │   ├── Badge.tsx
│   │   │   ├── Card.tsx
│   │   │   ├── Dialog.tsx
│   │   │   ├── DropdownMenu.tsx
│   │   │   ├── Input.tsx
│   │   │   ├── Select.tsx
│   │   │   ├── Textarea.tsx
│   │   │   ├── Tooltip.tsx
│   │   │   ├── Tabs.tsx
│   │   │   ├── Separator.tsx
│   │   │   ├── ScrollArea.tsx
│   │   │   └── Skeleton.tsx
│   │   ├── layout/
│   │   │   ├── AppShell.tsx       # root layout: sidebar + main content area
│   │   │   ├── Sidebar.tsx        # project list nav + collapse toggle
│   │   │   ├── TopBar.tsx         # breadcrumb + theme toggle + export button
│   │   │   └── PageContainer.tsx  # max-width + padding wrapper
│   │   ├── common/
│   │   │   ├── StatusBadge.tsx    # colour-coded badge for task/feature status enums
│   │   │   ├── PriorityBadge.tsx  # colour-coded badge for priority enums
│   │   │   ├── TypeBadge.tsx      # [FEATURE] / [PHASE] badge
│   │   │   ├── EmptyState.tsx     # icon + message for empty list views
│   │   │   ├── ErrorState.tsx     # error boundary fallback
│   │   │   ├── LoadingSkeleton.tsx
│   │   │   ├── ConfirmDialog.tsx  # reusable delete/destructive confirm modal
│   │   │   ├── MarkdownViewer.tsx # renders markdown fields (react-markdown)
│   │   │   ├── MarkdownEditor.tsx # textarea with preview toggle
│   │   │   ├── InlineEdit.tsx     # click-to-edit text field (used for names)
│   │   │   ├── SortableList.tsx   # drag-to-reorder wrapper (dnd-kit)
│   │   │   └── ConnectionIndicator.tsx  # WS live / disconnected status dot
│   │   ├── project/
│   │   │   ├── ProjectCard.tsx
│   │   │   ├── ProjectStatusSelect.tsx
│   │   │   ├── ProjectFormDialog.tsx   # create/edit modal
│   │   │   ├── ProjectGoalList.tsx
│   │   │   ├── ProjectGoalItem.tsx
│   │   │   ├── TechStackTable.tsx
│   │   │   ├── TechStackRow.tsx
│   │   │   ├── DecisionList.tsx
│   │   │   └── DecisionItem.tsx
│   │   ├── epic/
│   │   │   ├── EpicSection.tsx    # collapsible epic header with feature list inside
│   │   │   ├── EpicFormDialog.tsx
│   │   │   └── EpicStatusSelect.tsx
│   │   ├── feature/
│   │   │   ├── FeatureCard.tsx    # summary card used in roadmap/list views
│   │   │   ├── FeatureDetail.tsx  # full detail panel (criteria, notes, branch)
│   │   │   ├── FeatureFormDialog.tsx
│   │   │   ├── FeatureStatusSelect.tsx
│   │   │   ├── BranchInfoBadge.tsx
│   │   │   ├── TaskProgressBar.tsx
│   │   │   └── UserStoryList.tsx
│   │   ├── task/
│   │   │   ├── TaskItem.tsx       # single row in a task list
│   │   │   ├── TaskList.tsx       # ordered list with drag-to-reorder
│   │   │   ├── TaskFormDialog.tsx
│   │   │   └── TaskStatusToggle.tsx
│   │   ├── graph/
│   │   │   ├── DependencyGraph.tsx      # React Flow canvas wrapper
│   │   │   ├── GraphNode.tsx            # custom React Flow node (feature card in graph)
│   │   │   ├── GraphEdge.tsx            # custom edge with kind label (blocks / relates_to)
│   │   │   ├── GraphLegend.tsx          # coupling/cluster legend
│   │   │   ├── GraphControls.tsx        # zoom reset, fit-view, export PNG buttons
│   │   │   ├── GraphFilterBar.tsx       # filter by epic, status, scope
│   │   │   ├── ClusterHighlight.tsx     # visual overlay for connected component clusters
│   │   │   └── CriticalPathHighlight.tsx # highlights the longest topological chain
│   │   └── backlog/
│   │       ├── BacklogItemCard.tsx
│   │       ├── BacklogList.tsx
│   │       ├── BacklogFormDialog.tsx
│   │       ├── BacklogStatusSelect.tsx
│   │       └── BacklogPromoteDialog.tsx # promote backlog item → feature
│   ├── pages/
│   │   ├── ProjectsPage.tsx       # /projects — list all projects
│   │   ├── ProjectPage.tsx        # /projects/:id — roadmap + epics + features
│   │   ├── FeaturePage.tsx        # /projects/:id/features/:featureId — full detail
│   │   ├── GraphPage.tsx          # /projects/:id/graph — dependency graph view
│   │   ├── BacklogPage.tsx        # /projects/:id/backlog
│   │   ├── DocumentsPage.tsx      # /projects/:id/documents
│   │   └── NotFoundPage.tsx
│   ├── hooks/
│   │   ├── useWebSocket.ts        # connects to /api/v1/ws, invalidates queries on event
│   │   ├── useTheme.ts            # reads/writes theme to localStorage, toggles class on <html>
│   │   ├── useProject.ts          # convenience wrapper for project query + mutations
│   │   ├── useFeatures.ts
│   │   ├── useTasks.ts
│   │   ├── useGraph.ts            # fetches graph data + computes React Flow nodes/edges
│   │   └── useExport.ts           # triggers export and downloads the markdown file
│   ├── lib/
│   │   ├── api.ts                 # typed fetch client (base URL from VITE_API_URL env var)
│   │   ├── queryClient.ts         # TanStack Query client singleton
│   │   ├── ws.ts                  # WebSocket singleton manager (reconnect logic)
│   │   ├── cn.ts                  # clsx + tailwind-merge utility
│   │   └── graphLayout.ts         # dagre layout computation for React Flow
│   ├── store/
│   │   └── uiStore.ts             # Zustand: selected project, sidebar state, theme preference
│   ├── types/
│   │   └── api.ts                 # TypeScript interfaces mirroring all domain types
│   ├── App.tsx
│   └── main.tsx
├── tests/
│   ├── unit/                      # co-located *.test.tsx files in src/ are preferred; this dir for shared test utils
│   │   └── setup.ts               # Vitest setup: jsdom, @testing-library/jest-dom
│   └── e2e/
│       ├── playwright.config.ts
│       ├── projects.spec.ts
│       ├── features.spec.ts
│       ├── tasks.spec.ts
│       ├── graph.spec.ts
│       └── realtime.spec.ts       # WS push — creates a task via REST, asserts UI updates without reload
├── index.html
├── vite.config.ts
├── tailwind.config.ts
├── components.json                # shadcn/ui config
├── tsconfig.json
└── package.json
```

**Tasks:**

#### 15.A — Project setup & tooling
- [ ] **15.A.1** — Scaffold Vite + React + TypeScript project in `web/` (`npm create vite@latest web -- --template react-ts`); add to `.gitignore` (`web/node_modules`, `web/dist`).
- [ ] **15.A.2** — Install and configure Tailwind CSS v3 (`tailwind.config.ts`, `postcss.config.js`); set `darkMode: 'class'`; add `@fontsource/jetbrains-mono` and apply as default `font-family` in `tailwind.config.ts` and `index.css`.
- [ ] **15.A.3** — Install and configure shadcn/ui (`components.json` with `baseColor: slate`, `cssVariables: true`); add required shadcn components: Button, Badge, Card, Dialog, DropdownMenu, Input, Select, Textarea, Tooltip, Tabs, Separator, ScrollArea, Skeleton.
- [ ] **15.A.4** — Install remaining dependencies: `@tanstack/react-query` v5, `react-router-dom` v6, `zustand`, `reactflow` (React Flow v12), `@xyflow/react`, `dagre`, `@types/dagre`, `dnd-kit` (`@dnd-kit/core`, `@dnd-kit/sortable`), `react-markdown`, `clsx`, `tailwind-merge`, `lucide-react`.
- [ ] **15.A.5** — Install dev + test dependencies: `vitest`, `@vitest/ui`, `@testing-library/react`, `@testing-library/jest-dom`, `@testing-library/user-event`, `msw` (Mock Service Worker for API mocking in tests), `playwright`, `@playwright/test`; configure `vite.config.ts` for Vitest (jsdom environment, setupFiles).
- [ ] **15.A.6** — Add `VITE_API_URL` env var to `.env.example`; document that it defaults to `http://localhost:8080` for local dev.
- [ ] **15.A.7** — Update `Makefile` with `web-install`, `web-dev`, `web-build`, `web-test`, `web-test-e2e` targets.
- [ ] **15.A.8** — Update `Dockerfile` to add a frontend build stage: `node:22-alpine` → `npm ci && npm run build` in `web/` → copy `web/dist/` into the Go runtime stage at `/app/web/dist/`.
- [ ] **15.A.9** — Update Go `cmd/api/main.go` and router to serve `web/dist/` as SPA static files when `WEB_DIST_DIR` env var is set (`fs.Sub`, `http.FileServer`, catch-all 404 → `index.html`).
- [ ] **15.A.10** — Update `docker-compose.yml`: add `WEB_DIST_DIR=/app/web/dist` env var to the `api` service so the UI is accessible at `http://localhost:8080/` in production mode.

#### 15.B — Foundation layer (lib, types, store)
- [ ] **15.B.1** — `src/types/api.ts`: TypeScript interfaces for all domain types (Project, Epic, Feature, Task, BacklogItem, Document, Gap, FeatureDependency, GraphResponse, RoadmapView, etc.) and all API response envelopes (`ApiResponse<T>`, `ApiError`).
- [ ] **15.B.2** — `src/lib/api.ts`: typed `apiClient` with `get<T>`, `post<T>`, `put<T>`, `patch<T>`, `delete<T>` methods — wraps `fetch`, applies `Content-Type: application/json`, reads `data` from envelope, throws typed `ApiError` on error responses.
- [ ] **15.B.3** — `src/lib/cn.ts`: export `cn(...classes)` using `clsx` + `tailwind-merge`.
- [ ] **15.B.4** — `src/lib/queryClient.ts`: configure TanStack Query client (staleTime 30 s, retry 2, error boundary enabled).
- [ ] **15.B.5** — `src/lib/ws.ts`: `WebSocketManager` class with `connect(projectId)`, `disconnect()`, `onMessage(cb)` — handles exponential-backoff reconnect (max 5 attempts) and exposes a cleanup function for React `useEffect`.
- [ ] **15.B.6** — `src/lib/graphLayout.ts`: `computeLayout(nodes, edges)` using `dagre` with LR direction — returns React Flow `nodes` with computed `position` — pure function, fully unit-testable.
- [ ] **15.B.7** — `src/store/uiStore.ts`: Zustand store with `selectedProjectId`, `sidebarOpen`, `theme ('light'|'dark')`, `setTheme`, `toggleSidebar`.
- [ ] **15.B.8** — Unit tests for `api.ts` (MSW handlers for success and error responses), `cn.ts`, `graphLayout.ts` (dagre output positions for a small graph).

#### 15.C — Common components
- [ ] **15.C.1** — `StatusBadge.tsx`: maps `not_started | in_progress | completed | failed` to Tailwind colour variants via a lookup object; uses shadcn `Badge`. Test: renders correct label and colour class for each status value.
- [ ] **15.C.2** — `PriorityBadge.tsx`: maps `low | medium | high | critical` to colour variants. Test: all four values.
- [ ] **15.C.3** — `TypeBadge.tsx`: `[FEATURE]` vs `[PHASE]` badge. Test: both values render correct text.
- [ ] **15.C.4** — `EmptyState.tsx`: icon slot + title + optional description + optional action button. No logic. Test: renders title and action button when provided.
- [ ] **15.C.5** — `ErrorState.tsx`: error message display with optional retry button. Test: displays error message, calls `onRetry` when button clicked.
- [ ] **15.C.6** — `LoadingSkeleton.tsx`: configurable rows of animated Skeleton bars. Test: renders the requested number of skeleton rows.
- [ ] **15.C.7** — `ConfirmDialog.tsx`: wraps shadcn Dialog; accepts `title`, `description`, `onConfirm`, `onCancel`, `isOpen`; confirm button is destructive variant. Test: calls `onConfirm` on confirm click, calls `onCancel` on cancel.
- [ ] **15.C.8** — `MarkdownViewer.tsx`: renders a markdown string via `react-markdown` with prose Tailwind classes. Test: renders heading and paragraph nodes from input.
- [ ] **15.C.9** — `MarkdownEditor.tsx`: textarea with a "Preview" toggle tab that shows `MarkdownViewer`. Test: switching to preview renders markdown; switching back shows textarea with original value.
- [ ] **15.C.10** — `InlineEdit.tsx`: shows text as a clickable label; on click renders an Input; on blur or Enter commits value via `onChange` callback; on Escape cancels. Test: enter edit mode on click, commit on Enter, cancel on Escape.
- [ ] **15.C.11** — `SortableList.tsx`: wraps `@dnd-kit/sortable`; accepts `items`, `renderItem`, `onReorder` — calls `onReorder(newOrder)` after drag ends. Test: drag event triggers `onReorder` with updated ID array.
- [ ] **15.C.12** — `ConnectionIndicator.tsx`: green dot labelled "Live" when WS connected, amber "Reconnecting" when retrying, red "Offline" when disconnected. Props: `status: 'connected'|'reconnecting'|'disconnected'`. Test: all three states render correct label.

#### 15.D — Custom hooks
- [ ] **15.D.1** — `useWebSocket.ts`: uses `WebSocketManager` from `lib/ws.ts`; on message received, calls `queryClient.invalidateQueries` keyed by the event's `table` + `project_id`; returns `status: 'connected'|'reconnecting'|'disconnected'`. Test (Vitest): mock WS manager, verify `invalidateQueries` called on message with matching project.
- [ ] **15.D.2** — `useTheme.ts`: reads initial theme from `uiStore`; on mount, applies class `dark` to `document.documentElement`; exposes `theme` and `toggleTheme`. Test: `toggleTheme` changes `document.documentElement` class.
- [ ] **15.D.3** — `useProject.ts`: wraps TanStack Query hooks for `GET /projects/:id`, `PUT /projects/:id`, `PATCH /projects/:id/status`, `PATCH /projects/:id/working-branch`. Returns `project`, `isLoading`, `updateProject`, `updateStatus` etc. Test: MSW mock, verify loading and success states.
- [ ] **15.D.4** — `useFeatures.ts`: list + CRUD mutations for features under a project; includes optimistic update for status change. Test: optimistic update reverts on error.
- [ ] **15.D.5** — `useTasks.ts`: list + CRUD mutations for tasks under a feature; optimistic status toggle. Test: same pattern.
- [ ] **15.D.6** — `useGraph.ts`: fetches `GET /projects/:id/graph`, `GET /projects/:id/graph/order`, `GET /projects/:id/graph/independent-sets`; calls `computeLayout` and returns ready-to-use React Flow `nodes` and `edges`. Test: mock graph response, verify nodes include computed positions.
- [ ] **15.D.7** — `useExport.ts`: calls `GET /projects/:id/export`, triggers browser download of the returned markdown string as `<project-name>.md`. Test: verify download triggered with correct filename.

#### 15.E — Layout components
- [ ] **15.E.1** — `AppShell.tsx`: renders `Sidebar` (collapsible) + `<main>` content area side by side. Reads `sidebarOpen` from `uiStore`. Applies `dark` class at root when theme is dark. Test: sidebar visible/hidden based on store state.
- [ ] **15.E.2** — `Sidebar.tsx`: renders project list from TanStack Query; highlights active project; collapse toggle updates `uiStore.sidebarOpen`. Test: clicking collapse calls `toggleSidebar`.
- [ ] **15.E.3** — `TopBar.tsx`: breadcrumb navigation (project → feature name), theme toggle using `useTheme`, export button using `useExport`, `ConnectionIndicator` showing WS status. Test: theme toggle calls `toggleTheme`.
- [ ] **15.E.4** — `PageContainer.tsx`: stateless wrapper — `max-w-7xl mx-auto px-4 py-6`. No test needed.

#### 15.F — Project components
- [ ] **15.F.1** — `ProjectCard.tsx`: shows name, status badge, description excerpt, feature progress (`completed/total`). Clickable → navigates to `ProjectPage`. Test: renders all fields, click navigates.
- [ ] **15.F.2** — `ProjectStatusSelect.tsx`: shadcn Select listing all valid statuses; calls `onStatusChange(status)`. Test: selecting an option calls callback with value.
- [ ] **15.F.3** — `ProjectFormDialog.tsx`: create/edit modal with fields for name, description (markdown editor), status, default branch, DoD, DoR. Validates required fields. On submit calls `onSubmit(input)`. Test: submit with empty name shows validation error; valid submit calls `onSubmit`.
- [ ] **15.F.4** — `ProjectGoalList.tsx`: lists `ProjectGoal` items, each with a checkbox for achieved state and a delete button; renders `SortableList` for drag-to-reorder. Calls `onGoalAchieved`, `onGoalDelete`, `onReorder`. Test: checking checkbox calls `onGoalAchieved`.
- [ ] **15.F.5** — `ProjectGoalItem.tsx`: single goal row — checkbox, description text (`InlineEdit`), delete icon. Test: inline edit commits on Enter.
- [ ] **15.F.6** — `TechStackTable.tsx`: table of `TechStackEntry` rows, add-row button, drag-to-reorder rows. Test: renders all entries; add button triggers `onAdd`.
- [ ] **15.F.7** — `TechStackRow.tsx`: concern, choice, rationale cells — all `InlineEdit`; delete button. Test: editing concern calls `onChange`.
- [ ] **15.F.8** — `DecisionList.tsx`: filterable (by status) list of decisions. Test: filter by "open" hides decided items.
- [ ] **15.F.9** — `DecisionItem.tsx`: title, status badge, description, outcome section (shown if decided/deferred); "Resolve" and "Defer" action buttons. Test: clicking Resolve calls `onResolve`.

#### 15.G — Epic & Feature components
- [ ] **15.G.1** — `EpicSection.tsx`: collapsible accordion-style section — header with epic name, status badge, count of features; body contains sorted `FeatureCard` list with drag-to-reorder. Test: collapsed by default; click header expands.
- [ ] **15.G.2** — `EpicFormDialog.tsx`: create/edit modal for name, description, status. Test: submit calls `onSubmit` with form values.
- [ ] **15.G.3** — `EpicStatusSelect.tsx`: same pattern as `ProjectStatusSelect` but for `EpicStatus`. Test: option select calls callback.
- [ ] **15.G.4** — `FeatureCard.tsx`: compact card — type badge, name, status badge, task progress bar, branch info badge, epic label. Clickable → `FeaturePage`. Test: renders all fields present in props.
- [ ] **15.G.5** — `FeatureDetail.tsx`: full detail view panel — name (InlineEdit), description (MarkdownEditor), status select, success criteria, testing criteria, notes, branch info, task list, user story list. Test: renders markdown fields; status change calls `onStatusChange`.
- [ ] **15.G.6** — `FeatureFormDialog.tsx`: create/edit modal — name, description, type (feature/phase), epic selector, branch name, success criteria, testing criteria, notes. Test: required field validation.
- [ ] **15.G.7** — `FeatureStatusSelect.tsx`: status select for features. Test: all status options present.
- [ ] **15.G.8** — `BranchInfoBadge.tsx`: shows branch name as a monospace badge with a copy-to-clipboard icon. Test: clicking copy calls `navigator.clipboard.writeText`.
- [ ] **15.G.9** — `TaskProgressBar.tsx`: thin progress bar + `N / M` label. Pure display component. Test: 3/5 renders 60% width bar.
- [ ] **15.G.10** — `UserStoryList.tsx`: list of user story accordions — title, description, acceptance criteria (markdown). Test: renders all stories.

#### 15.H — Task components
- [ ] **15.H.1** — `TaskItem.tsx`: single task row — status toggle checkbox, name (InlineEdit), testing criteria popover icon, delete button. Calls `onStatusChange`, `onNameChange`, `onDelete`. Test: checking checkbox calls `onStatusChange('completed')`.
- [ ] **15.H.2** — `TaskList.tsx`: wraps `SortableList` with `TaskItem`s; add-task inline input at bottom. Calls `onReorder`, `onAdd`. Test: drag calls `onReorder`.
- [ ] **15.H.3** — `TaskFormDialog.tsx`: full create/edit modal — name, description, testing criteria (MarkdownEditor), status select, order index. Test: required field validation.
- [ ] **15.H.4** — `TaskStatusToggle.tsx`: standalone icon-only toggle cycling through all four statuses with colour coding. Test: each click advances status; wraps back to `not_started` after `failed`.

#### 15.I — Dependency graph components
- [ ] **15.I.1** — `DependencyGraph.tsx`: React Flow canvas; receives computed `nodes` and `edges` from `useGraph`; renders `GraphNode` and `GraphEdge` custom types; includes `GraphControls`, `GraphLegend`, `GraphFilterBar`, `ClusterHighlight`, `CriticalPathHighlight` overlays. Calls `fitView` on mount. Test: renders without crashing when nodes/edges empty; snapshot test for small graph.
- [ ] **15.I.2** — `GraphNode.tsx`: custom React Flow node — feature card mini-view inside the node: name, status badge, epic label, task progress bar; node border colour encodes coupling score (green=low, amber=medium, red=high). Test: high coupling score renders red border class.
- [ ] **15.I.3** — `GraphEdge.tsx`: custom edge — animated dashed line for `blocks`, solid for `relates_to`; label in the middle of the edge. Test: `blocks` kind renders dashed line class.
- [ ] **15.I.4** — `GraphLegend.tsx`: static legend panel — edge styles (blocks/relates_to), node border coupling colours, cluster fill colours. No interactivity. Test: renders all legend items.
- [ ] **15.I.5** — `GraphControls.tsx`: Fit View, Zoom In, Zoom Out buttons + "Export PNG" (uses React Flow `getNodes`/`toPng`). Test: Export PNG button calls `toPng`.
- [ ] **15.I.6** — `GraphFilterBar.tsx`: multi-select filters for epic, status, scope; calls `onFilterChange(filters)`; updates which nodes are visible (hidden via `hidden: true` on React Flow node). Test: selecting epic filter calls `onFilterChange` with epic ID.
- [ ] **15.I.7** — `ClusterHighlight.tsx`: draws translucent coloured hull polygons behind node clusters using React Flow `Background` layer. Receives cluster membership from `useGraph`. Test: one polygon rendered per cluster.
- [ ] **15.I.8** — `CriticalPathHighlight.tsx`: highlights edges on the longest topological chain with a thicker gold stroke using React Flow edge animation. Test: edges in critical path list receive the highlight class.

#### 15.J — Backlog components
- [ ] **15.J.1** — `BacklogItemCard.tsx`: card with title, type badge, priority badge, status badge, source label, optional feature link. Test: renders all provided fields.
- [ ] **15.J.2** — `BacklogList.tsx`: filterable list (status, type, priority) of `BacklogItemCard`s; "Add Item" button. Test: filter by type hides non-matching cards.
- [ ] **15.J.3** — `BacklogFormDialog.tsx`: create/edit modal — title, description, type, priority, status, source, feature link (optional select). Test: required field validation.
- [ ] **15.J.4** — `BacklogStatusSelect.tsx`: status select for backlog items. Test: all status options present.
- [ ] **15.J.5** — `BacklogPromoteDialog.tsx`: confirm modal that calls `POST /backlog/:id/promote`; on success navigates to the new feature. Test: calls `onPromote` and shows success toast.

#### 15.K — Pages
- [ ] **15.K.1** — `ProjectsPage.tsx` (`/projects`): header + "New Project" button + grid of `ProjectCard`. Uses `useQuery` for projects list. Empty state when no projects. Test: renders project cards; empty state renders when list is empty.
- [ ] **15.K.2** — `ProjectPage.tsx` (`/projects/:id`): `TopBar` + tabs (Roadmap, Goals, Tech Stack, Decisions, Backlog, Documents). Roadmap tab renders epics → `EpicSection` with `FeatureCard` children. Mounts `useWebSocket` for project. Test: roadmap tab active by default; switching tabs renders correct content.
- [ ] **15.K.3** — `FeaturePage.tsx` (`/projects/:id/features/:featureId`): `FeatureDetail` + `TaskList` + `UserStoryList` in a two-column layout. Test: renders feature name; task list visible.
- [ ] **15.K.4** — `GraphPage.tsx` (`/projects/:id/graph`): full-height `DependencyGraph` + `GraphFilterBar` above. Uses `useGraph`. `TopBar` shows "Topological Order" and "Independent Sets" side panels that can be toggled. Test: graph renders; filter panel opens on button click.
- [ ] **15.K.5** — `BacklogPage.tsx` (`/projects/:id/backlog`): `BacklogList` full width; promote action navigates to the new feature. Test: backlog items render.
- [ ] **15.K.6** — `DocumentsPage.tsx` (`/projects/:id/documents`): list of document cards filtered by type; clicking opens a full-screen markdown viewer/editor dialog. Test: type filter reduces visible documents.
- [ ] **15.K.7** — `NotFoundPage.tsx`: simple 404 message with a "Back to Projects" link. Test: renders the link.

#### 15.L — End-to-end tests (Playwright)
- [ ] **15.L.1** — `playwright.config.ts`: targets `http://localhost:8080`; uses Docker Compose stack as the test environment (`webServer` config via `docker compose up`).
- [ ] **15.L.2** — `projects.spec.ts`: create a project via the UI form, verify it appears in the list, edit the name, delete the project.
- [ ] **15.L.3** — `features.spec.ts`: navigate to a project, create an epic, create a feature inside it, mark feature in-progress, verify status badge updates.
- [ ] **15.L.4** — `tasks.spec.ts`: open a feature, add a task, check the checkbox to complete it, verify progress bar updates in the parent feature card.
- [ ] **15.L.5** — `graph.spec.ts`: navigate to graph view, verify nodes appear for existing features, apply epic filter and verify non-matching nodes are hidden.
- [ ] **15.L.6** — `realtime.spec.ts`: open the UI in one Playwright page; in a second context send a `PATCH /tasks/:id/status` REST call directly; verify the first page updates the task status without a page reload (WebSocket push + query invalidation).

#### 15.M — Go static file serving & build integration
- [ ] **15.M.1** — `internal/api/router.go`: add SPA static file handler — when `cfg.WebDistDir != ""`, serve all unmatched routes from `os.DirFS(cfg.WebDistDir)` with `index.html` fallback.
- [ ] **15.M.2** — `internal/config/config.go`: add `WebDistDir string \`env:"WEB_DIST_DIR"\`` field.
- [ ] **15.M.3** — `Dockerfile`: add frontend build stage before the Go build stage; copy `web/dist/` to `/app/web/dist/` in the runtime image.
- [ ] **15.M.4** — `Makefile`: `web-install`, `web-dev`, `web-build`, `web-test` (Vitest), `web-test-e2e` (Playwright); update `docker-build` to include frontend build step.
- [ ] **15.M.5** — Update `README.md`: document the frontend stack, how to run the dev server, how to run component tests and e2e tests, how the production image serves the UI.

---

## Definition of Ready (before any code)

- [ ] All open decisions above resolved
- [ ] `go.mod` initialised with correct module path
- [ ] Coding style rules agreed and documented (above)
- [ ] Migrations reviewed for correctness (indexes, FK constraints, cascade rules)
- [ ] API surface reviewed — no missing endpoints, no ambiguous routes

---

## Definition of Done (per task)

- Code compiles with zero warnings
- Unit tests written and passing
- `golangci-lint` passes on changed files
- Handler changes covered by `httptest` tests
- No unexported function longer than ~50 lines
- Context passed to all DB/service calls

### Frontend Definition of Done (per component/hook)

- Each component lives in its own `.tsx` file
- Each component has a co-located `.test.tsx` covering: renders without crash, all interactive callbacks fire, all enum-driven prop variants render correctly
- No component exceeds ~150 lines; split into sub-components if needed
- No inline styles — all styling via Tailwind classes and `cn()`
- Works correctly in both light and dark mode (verified visually in Storybook or manually)
- Accessible: interactive elements have accessible labels; keyboard-navigable
- Vitest passes with no skipped tests
- Playwright e2e golden path covered for any new page or user flow
