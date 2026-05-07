# LRU Cache Visualizer

## Overview

Interactive LRU Cache built in TypeScript with a doubly-linked list + hashmap implementation, exposed via a tRPC backend, and visualised in a Vite/React/Tailwind frontend. Containerised with Docker Compose and PostgreSQL.

---

**Status:** planning  
**Default Branch:** `main`

---

## Definition of Ready

Requirements are clear, acceptance criteria are written, dependencies are identified.

---

## Definition of Done

Feature is implemented with passing unit tests, tRPC types shared between client and server, UI component is interactive and visualises the internal data structures clearly.

---

## Implementation Plan

### Epic: Foundation & Infrastructure

Monorepo workspace, Docker Compose with Postgres, TypeScript config, and shared package scaffolding.

#### ⬜ Monorepo workspace setup `feature`

Initialise a pnpm workspace monorepo with packages: shared (types/schemas), server (tRPC backend), and client (Vite/React frontend).

**Success Criteria**

pnpm install works from root; each package builds and type-checks independently.

**Testing Criteria**

CI runs tsc --noEmit across all packages with zero errors.

**Tasks**

- ⬜ Initialise git repo with .gitignore (node_modules, dist, .env, *.local)
- ⬜ Create pnpm-workspace.yaml
- ⬜ Scaffold root package.json with workspace scripts
- ⬜ Create tsconfig.base.json with strict settings
- ⬜ Scaffold packages/shared, packages/server, packages/client

#### ⬜ Docker Compose with PostgreSQL `feature`

Docker Compose file with services: app (Node.js tRPC server) and postgres. Include .env.example, volume for postgres data, and health-check on postgres.

**Success Criteria**

docker compose up starts all services; app connects to postgres on startup; docker compose down cleans up.

**Testing Criteria**

docker compose up --build exits cleanly; health endpoint returns 200.

**Tasks**

- ⬜ Write Dockerfile for server package
- ⬜ Write docker-compose.yml with app and postgres services
- ⬜ Create .env.example
- ⬜ Add postgres health-check and wait logic
- ⬜ Verify docker compose up --build starts cleanly

#### ⬜ Shared TypeScript package `feature`

packages/shared contains Zod schemas and inferred TypeScript types for CacheEntry, CacheState, LinkedListNode, OperationRecord. Consumed by both server and client.

**Success Criteria**

server and client import types from @lru/shared with no duplication.

**Testing Criteria**

tsc --noEmit passes; no any types in shared package.

**Tasks**

- ⬜ Define Zod schemas for LinkedListNode and CacheEntry
- ⬜ Define Zod schema for CacheState
- ⬜ Define Zod schemas for OperationType and OperationRecord
- ⬜ Export all inferred TypeScript types from index.ts
- ⬜ Write unit tests for schema parse and safeParse

---

### Epic: LRU Cache Engine

Core TypeScript implementation of the LRU cache using a doubly-linked list and a HashMap, developed TDD.

#### ⬜ DoublyLinkedList implementation `feature`

Generic DoublyLinkedList<K,V> with insertFront, remove, moveToFront, removeLast, toArray. Each node holds key, value, prev, next.

**Success Criteria**

All list operations maintain correct prev/next pointers; toArray returns MRU→LRU order.

**Testing Criteria**

Unit tests cover: insert, remove, moveToFront, removeLast, edge cases (single node, empty list). 100% branch coverage.

**User Stories**

##### As a developer, I can rely on the DoublyLinkedList to maintain correct MRU-to-LRU order after any operation

The DoublyLinkedList is the internal ordering backbone of the LRU cache. It must correctly track insertion order and support O(1) moves so the LRU cache itself stays O(1).

*Acceptance Criteria*

- [ ] insertFront places a new node immediately after HEAD
- [ ] remove correctly relinks prev and next for middle, head-adjacent, and tail-adjacent nodes
- [ ] moveToFront is equivalent to remove + insertFront in a single operation
- [ ] removeLast removes the node immediately before TAIL and returns its key
- [ ] toArray returns nodes as plain objects in MRU-to-LRU order
- [ ] All edge cases (single node, empty list) are covered by tests

**Tasks**

- ⬜ Write failing tests for insertFront
- ⬜ Implement DoublyLinkedList.insertFront
- ⬜ Write failing tests for remove
- ⬜ Implement DoublyLinkedList.remove
- ⬜ Write failing tests for moveToFront
- ⬜ Implement DoublyLinkedList.moveToFront
- ⬜ Write failing tests for removeLast
- ⬜ Implement DoublyLinkedList.removeLast
- ⬜ Write failing tests for toArray
- ⬜ Implement DoublyLinkedList.toArray

#### ⬜ LRUCache class `feature`

LRUCache<K,V> using DoublyLinkedList + Map. Implements get(key), put(key,value), delete(key), clear(), resize(capacity), getSnapshot() returning full CacheState.

**Success Criteria**

get returns -1/null on miss; put evicts LRU item when at capacity; getSnapshot reflects correct order.

**Testing Criteria**

Unit tests cover: capacity=1, capacity=N, eviction order, hit/miss tracking, resize, clear. Table-driven tests.

**User Stories**

##### As a developer, I can use the LRUCache to store and retrieve key-value pairs with correct eviction of the least-recently-used item

The LRUCache is the core data structure of the project. It must enforce O(1) get and put with correct LRU eviction semantics.

*Acceptance Criteria*

- [ ] get(key) returns the value and promotes the key to MRU; returns null on miss
- [ ] put(key, value) inserts or updates; evicts the LRU key when at capacity
- [ ] delete(key) removes the key from both the list and the map
- [ ] clear() resets the cache to empty with zeroed counters
- [ ] resize(n) evicts excess LRU items when n < current size
- [ ] getSnapshot() returns a complete CacheState reflecting current list order and map contents

**Tasks**

- ⬜ Write failing tests for LRUCache.get (hit and miss)
- ⬜ Implement LRUCache.get
- ⬜ Write failing tests for LRUCache.put (insert, update, eviction)
- ⬜ Implement LRUCache.put
- ⬜ Write failing tests for LRUCache.delete
- ⬜ Implement LRUCache.delete
- ⬜ Write failing tests for LRUCache.clear
- ⬜ Implement LRUCache.clear
- ⬜ Write failing tests for LRUCache.resize
- ⬜ Implement LRUCache.resize
- ⬜ Write failing tests for LRUCache.getSnapshot
- ⬜ Implement LRUCache.getSnapshot

#### ⬜ Operation event emitter `feature`

LRUCache emits typed events (HIT, MISS, PUT, EVICT, DELETE, CLEAR, RESIZE) after each mutation. Events include before/after snapshots for replay.

**Success Criteria**

Each cache operation emits the correct event type with correct payload.

**Testing Criteria**

Unit tests assert event type and payload for each operation type.

**Tasks**

- ⬜ Write failing tests for HIT and MISS events on get
- ⬜ Implement EventEmitter integration in LRUCache
- ⬜ Write failing tests for PUT and EVICT events on put
- ⬜ Write failing tests for DELETE, CLEAR, and RESIZE events
- ⬜ Implement remaining event emissions

---

### Epic: tRPC Backend Service

Express + tRPC server exposing cache operations and persisting operation history to PostgreSQL.

#### ⬜ Express + tRPC server `feature`

Fastify (or Express) server with tRPC adapter. Single LRUCache instance held in process memory. Connects to Postgres on startup for operation history.

**Success Criteria**

Server starts on PORT; /trpc/* routes respond; graceful shutdown on SIGTERM.

**Testing Criteria**

Integration test: server starts, basic health call returns 200.

**Tasks**

- ⬜ Install Fastify and @trpc/server adapter
- ⬜ Create server entry point with env config
- ⬜ Create singleton LRUCache instance
- ⬜ Wire Postgres connection on startup
- ⬜ Implement graceful shutdown
- ⬜ Write integration test: server starts and /health responds

#### ⬜ Cache tRPC router `feature`

tRPC router with procedures: cache.get, cache.put, cache.delete, cache.clear, cache.resize, cache.getState. All return typed CacheState. Zod input validation.

**Success Criteria**

All procedures return correct typed responses; invalid input returns zod validation error.

**Testing Criteria**

Unit tests per procedure using a fresh LRUCache instance; test eviction triggers correct state.

**User Stories**

##### As a frontend developer, I can call typed tRPC procedures to read and mutate the cache without writing any REST boilerplate

tRPC gives the frontend compile-time safety over all cache operations. No hand-written fetch calls or manual type assertions.

*Acceptance Criteria*

- [ ] cache.getState returns CacheState with full type inference on the client
- [ ] cache.get(key) returns {hit, value, state} — TypeScript knows all fields
- [ ] cache.put(key, value) accepts only string key and string|number value
- [ ] cache.delete, cache.clear, cache.resize are all callable with correct types
- [ ] Invalid inputs are rejected at the Zod layer with a structured error response

**Tasks**

- ⬜ Write tests for cache.getState procedure
- ⬜ Implement cache.getState procedure
- ⬜ Write tests for cache.get procedure
- ⬜ Implement cache.get procedure
- ⬜ Write tests for cache.put procedure including eviction
- ⬜ Implement cache.put procedure
- ⬜ Write tests for cache.delete, cache.clear, and cache.resize
- ⬜ Implement cache.delete, cache.clear, and cache.resize procedures
- ⬜ Compose appRouter from cache and history sub-routers

#### ⬜ Operation history persistence `feature`

Postgres table operation_log stores each cache event (type, key, value, evictedKey, timestamp). tRPC router exposes history.list with pagination.

**Success Criteria**

Every cache mutation writes a row to operation_log; history.list returns newest-first with cursor pagination.

**Testing Criteria**

Integration tests: PUT writes log row; history.list returns correct records.

**User Stories**

##### As a user, I can refresh the page and still see the full operation history because it is persisted in PostgreSQL

In-memory LRU state is ephemeral, but the operation log in Postgres survives restarts and gives the history panel its data.

*Acceptance Criteria*

- [ ] Every cache mutation (PUT, GET, DELETE, CLEAR, RESIZE) writes a row to operation_log
- [ ] history.list returns rows newest-first
- [ ] Pagination cursor allows loading older records
- [ ] History survives a server restart (data is in Postgres, not memory)

**Tasks**

- ⬜ Write SQL migration for operation_log table
- ⬜ Run migration automatically on server startup
- ⬜ Subscribe LRUCache event emitter to write to operation_log
- ⬜ Write tests for history.list procedure
- ⬜ Implement history.list tRPC procedure

---

### Epic: Frontend Visualisation

Vite/React/Tailwind interactive UI that visualises the LRU cache state, the doubly-linked list nodes, and the hashmap entries.

#### ⬜ Vite + React + Tailwind scaffold `feature`

Create packages/client with Vite, React 18, TypeScript, Tailwind CSS v3, and ESLint/Prettier. Dark-mode capable.

**Success Criteria**

vite dev starts; Tailwind classes apply; tsc --noEmit passes.

**Testing Criteria**

Vitest renders a smoke-test component without errors.

**Tasks**

- ⬜ Scaffold packages/client with Vite React-TS template
- ⬜ Install and configure Tailwind CSS v3
- ⬜ Configure path alias @ -> src in vite.config.ts and tsconfig.json
- ⬜ Configure ESLint with TypeScript and React rules
- ⬜ Write smoke test: App component renders without errors

#### ⬜ tRPC client integration `feature`

Configure @trpc/client and @tanstack/react-query. Single trpc client instance; all cache procedures available as typed hooks.

**Success Criteria**

useMutation and useQuery hooks auto-complete with correct types from server router.

**Testing Criteria**

Vitest with MSW mocks tRPC responses; component renders mocked state correctly.

**Tasks**

- ⬜ Install @trpc/client, @trpc/react-query, @tanstack/react-query
- ⬜ Create src/lib/trpc.ts singleton
- ⬜ Wrap App in QueryClientProvider and tRPC provider
- ⬜ Write test: useMutation hook fires with correct args

#### ⬜ CacheStatsPanel component `feature`

Displays capacity, current size, total hits, total misses, hit-rate %. Single responsibility: read-only stats display from CacheState.

**Success Criteria**

Stats update after every cache operation; hit-rate % is accurate.

**Testing Criteria**

Unit test: renders correct values for given CacheState prop.

**Tasks**

- ⬜ Write unit test for CacheStatsPanel with mock CacheState prop
- ⬜ Implement CacheStatsPanel component
- ⬜ Connect CacheStatsPanel to cache.getState query in App

#### ⬜ LinkedListVisualizer component `feature`

Renders the doubly-linked list as horizontal node cards with arrows (prev/next). HEAD and TAIL sentinel nodes labelled. MRU node highlighted. Each node shows key and value.

**Success Criteria**

Node order matches CacheState.list (MRU first); arrows point correctly; highlighted node changes on interaction.

**Testing Criteria**

Unit test: given N-node CacheState, renders N node cards in correct order.

**User Stories**

##### As a user, I can see the doubly-linked list rendered as a row of nodes with arrows so I understand the MRU-to-LRU ordering

The LinkedListVisualizer is the centrepiece of the UI. It must make the internal linked-list structure tangible and immediately readable.

*Acceptance Criteria*

- [ ] Each cache entry appears as a card showing its key and value
- [ ] Cards are ordered MRU (left) to LRU (right)
- [ ] Bidirectional arrows between adjacent cards indicate prev/next pointers
- [ ] HEAD and TAIL sentinel labels bookend the list
- [ ] The most recently used node is visually highlighted
- [ ] The list updates after every cache operation

**Tasks**

- ⬜ Write unit test: renders correct node count and order
- ⬜ Implement NodeCard sub-component
- ⬜ Implement arrow connectors between nodes
- ⬜ Implement HEAD and TAIL sentinel labels
- ⬜ Implement LinkedListVisualizer layout
- ⬜ Highlight MRU node on active key change

#### ⬜ HashmapVisualizer component `feature`

Renders the hashmap as a grid of key→value cells. Highlights the cell matching the most recently accessed key. Shows bucket index visually.

**Success Criteria**

Grid reflects all entries in CacheState.map; recently accessed key is highlighted.

**Testing Criteria**

Unit test: given CacheState, renders correct number of cells with correct key/value labels.

**User Stories**

##### As a user, I can see the hashmap rendered as a grid of key→value cells so I understand how O(1) lookup works alongside the linked list

The HashmapVisualizer complements the LinkedListVisualizer by showing the other half of the LRU data structure — the map that enables O(1) access.

*Acceptance Criteria*

- [ ] Each map entry renders as a cell showing key and value
- [ ] Cell count matches the current cache size
- [ ] The cell for the most recently accessed key is highlighted
- [ ] Grid updates after every cache operation

**Tasks**

- ⬜ Write unit test: renders correct cell count for given map entries
- ⬜ Implement MapCell sub-component
- ⬜ Implement HashmapVisualizer grid layout
- ⬜ Highlight recently accessed cell via activeKey prop

#### ⬜ ControlPanel component `feature`

Interactive panel with inputs for: GET (key), PUT (key, value), DELETE (key), CLEAR, RESIZE (new capacity). Submits tRPC mutations; shows immediate feedback (hit/miss badge).

**Success Criteria**

Each action triggers the correct tRPC mutation; cache state refreshes automatically after mutation.

**Testing Criteria**

Unit test: submit GET fires trpc.cache.get with correct key; submit PUT fires trpc.cache.put.

**User Stories**

##### As a user, I can interact with the cache via a control panel and immediately see the visualisers update

The ControlPanel is the primary interaction surface. Every action must trigger a visible change in the LinkedListVisualizer and HashmapVisualizer so the user can directly observe LRU behaviour.

*Acceptance Criteria*

- [ ] GET form shows a HIT (green) or MISS (red) badge after submission
- [ ] PUT form adds a node to the visualiser; if at capacity the LRU node disappears
- [ ] DELETE form removes the corresponding node from both visualisers
- [ ] CLEAR button empties both visualisers instantly
- [ ] RESIZE input updates the capacity stat and triggers eviction if needed

**Tasks**

- ⬜ Write unit tests for GET form submission
- ⬜ Implement GetForm sub-component
- ⬜ Write unit tests for PUT form submission
- ⬜ Implement PutForm sub-component
- ⬜ Write unit tests for DELETE form submission
- ⬜ Implement DeleteForm sub-component
- ⬜ Implement CLEAR button
- ⬜ Implement RESIZE control
- ⬜ Compose ControlPanel from all sub-components

#### ⬜ OperationHistoryPanel component `feature`

Scrollable list of the last N operations from history.list tRPC query. Each row shows: operation type badge, key, value (if any), evicted key (if any), timestamp. Single responsibility: display only.

**Success Criteria**

History panel auto-scrolls to newest entry; operation type colour-coded (HIT=green, MISS=red, EVICT=orange).

**Testing Criteria**

Unit test: renders correct number of rows for given history array prop.

**User Stories**

##### As a user, I can review a scrollable history of all cache operations so I can replay and understand the sequence of events

The OperationHistoryPanel provides a persistent audit trail, letting users trace exactly why the cache is in its current state.

*Acceptance Criteria*

- [ ] Each operation appears as a row with a colour-coded type badge (HIT=green, MISS=red, PUT=blue, EVICT=orange, DELETE=grey, CLEAR=purple, RESIZE=yellow)
- [ ] Rows show key, value (where applicable), evicted key (where applicable), and relative timestamp
- [ ] Panel auto-scrolls to the newest entry after each operation
- [ ] History persists across page refreshes (stored in PostgreSQL)

**Tasks**

- ⬜ Write unit test: renders correct row count for history array prop
- ⬜ Implement OperationRow sub-component
- ⬜ Implement OperationHistoryPanel
- ⬜ Connect OperationHistoryPanel to history.list tRPC query in App

---

### Epic: Integration & Polish

Animations, E2E tests, production Docker build, and UX refinements.

#### ⬜ CSS transition animations `feature`

Animate node insertion (slide-in from left), eviction (fade-out + scale-down), and MRU promotion (pulse highlight) using Tailwind transition utilities and Framer Motion.

**Success Criteria**

Animations play smoothly at 60fps; no layout shift; reduced-motion media query disables animations.

**Testing Criteria**

Smoke test: animation CSS classes are applied/removed on state change.

**Tasks**

- ⬜ Install Framer Motion
- ⬜ Animate node insertion in LinkedListVisualizer
- ⬜ Animate node eviction in LinkedListVisualizer
- ⬜ Animate MRU promotion highlight
- ⬜ Add prefers-reduced-motion support

#### ⬜ E2E integration tests `feature`

Playwright tests covering the golden path: PUT N items, GET causing eviction, visualiser reflects correct state. Run against docker compose stack.

**Success Criteria**

All Playwright tests pass in CI against the containerised stack.

**Testing Criteria**

At least 5 E2E scenarios covering happy path, eviction, miss, clear, and resize.

**Tasks**

- ⬜ Install and configure Playwright
- ⬜ E2E test: PUT items up to capacity then verify visualiser node count
- ⬜ E2E test: GET causes LRU eviction
- ⬜ E2E test: GET on missing key shows MISS badge
- ⬜ E2E test: CLEAR resets visualiser to empty
- ⬜ E2E test: RESIZE changes capacity stat

#### ⬜ Production Docker build `feature`

Multi-stage Dockerfile: build stage compiles TypeScript; prod stage runs Node with minimal image. docker compose prod profile uses prod image.

**Success Criteria**

Production image is under 200MB; app starts and serves correctly from prod image.

**Testing Criteria**

docker build succeeds; smoke test against prod image returns 200 on health endpoint.

**Tasks**

- ⬜ Write multi-stage Dockerfile for server
- ⬜ Write multi-stage Dockerfile for client
- ⬜ Add prod profile to docker-compose.yml
- ⬜ Verify prod image size is under 200MB
- ⬜ Smoke test prod stack
