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
- Add `BulkUpdateStatus(ctx, ids []uuid.UUID, status TaskStatus) ([]*Task, error)` to `TaskService` and `TaskRepository`
- Postgres: `UPDATE tasks SET status=$1, updated_at=now() WHERE id = ANY($2) RETURNING ...`
- REST: `PATCH /tasks/status` with body `{ "ids": [...], "status": "completed" }`
- MCP tool: `bulk_update_task_status(ids[], status)` — returns updated tasks
- OpenAPI + handler tests

**13.2 — Testing criteria on tasks**
- Migration: add `testing_criteria TEXT NOT NULL DEFAULT ''` to `tasks`
- Add `TestingCriteria string` to `domain.Task`, `CreateTaskInput`, `UpdateTaskInput`
- Update `taskColumns` constant in postgres repo + scan + insert + update queries
- Expose in REST handler (already passes through `UpdateTaskInput`)
- Expose in MCP `create_task` + `update_task` tools (add `testing_criteria` string param)
- OpenAPI schema update

**13.3 — Timestamps on export**
- Update `ExportService` Markdown template to render `created_at` on features and `updated_at` on tasks when non-zero
- Format: `Created: 2025-01-15` / `Updated: 2025-01-20` in italics beneath each entry
- No schema or service changes needed — timestamps already on all domain types

**13.4 — Duplicate project name warning**
- In `ProjectService.Create`: before insert, call `repo.ExistsByName(ctx, name)` — returns bool
- Add `ExistsByName(ctx context.Context, name string) (bool, error)` to `ProjectRepository` interface and Postgres impl
- If true, return a wrapped sentinel error `ErrDuplicateProjectName` (HTTP 409 / MCP error)
- Unit test: mock returns true, verify service surfaces the error

**13.5 — Epic status field**
- Migration: add `status TEXT NOT NULL DEFAULT 'not_started'` + check constraint to `epics`
- Domain: add `EpicStatus` type + constants (`not_started | in_progress | completed | failed`), add `Status EpicStatus` to `Epic`; add `Status *EpicStatus` to `CreateEpicInput` + `UpdateEpicInput`; add `UpdateEpicStatusInput`
- Update `epicColumns`, scan, insert, update queries in postgres repo
- Add `UpdateStatus(ctx, id, status) (*Epic, error)` to `EpicService` + `EpicRepository`
- REST: `PATCH /epics/{id}/status` endpoint
- MCP tool: `update_epic_status(epic_id, status)` tool
- Update `list_epics` / `batch_create_epics` to accept and return status
- OpenAPI schema + handler test

---

## Open Decisions (to confirm before Phase 0)

1. ~~**MCP transport**~~: **Resolved — SSE default, configurable via `MCP_TRANSPORT=stdio|sse`.** SSE is the default because it works in containers and supports multiple concurrent agents. Switch to `stdio` for local Claude Desktop use.
2. **Authentication**: For local use, no auth initially. For cloud deployment, a simple API-key header middleware should be added in Phase 9 or as Phase 10. Worth scaffolding the middleware slot now even if it's a passthrough.
3. ~~**Git operations**~~: **Resolved — metadata only** for v1. The agent creates branches and commits; the tracker stores `branch_name`, `base_branch`, `commit_hash`, and `project.working_branch`. Real `git` shell-out is a future phase.
4. ~~**Order of MCP vs HTTP**~~: **Resolved — both start concurrently** in separate `errgroup` goroutines within the same process. HTTP on `:8080`, MCP on `:8081`. The service layer is fully initialized before either server starts, so order is irrelevant.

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
