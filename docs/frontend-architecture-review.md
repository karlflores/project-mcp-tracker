# Frontend Architecture Review

Date: 2026-05-02

Scope reviewed:

- Frontend app in `packages/web`
- Shared type and business-rule integration with `packages/types` and `packages/api`
- API client, React Query cache usage, WebSocket invalidation, persistence, tests, and build output

Verification run:

- `pnpm --filter @gd-db/web test` passed: 3 files, 22 tests
- `pnpm --filter @gd-db/web build` passed
- Production build highlights:
  - `dist/assets/index-*.js`: 451.50 kB, 132.51 kB gzip
  - `dist/assets/DashboardsPage-*.js`: 420.38 kB, 121.84 kB gzip
  - CSS: 41.30 kB, 7.76 kB gzip

## Executive Summary

The frontend is functional and already has several good foundations: React Query is in place, major non-default tabs are lazy loaded, Radix-style UI primitives exist, the API has Fastify schemas, and the backend has a small TTL cache. The biggest improvement opportunity is not a wholesale rewrite. It is to make the current patterns more explicit and reusable.

The main risks are:

1. Frontend domain rules and types are duplicated instead of consistently imported from shared packages.
2. Large page/components combine data fetching, mutations, permission checks, local UI state, and rendering.
3. Query keys and invalidation rules are repeated by hand, which makes stale data likely as the app grows.
4. The cache strategy depends on WebSocket invalidation, but the current WebSocket mapping is narrow and has a reconnect cleanup bug.
5. Test coverage is thin for the parts that carry the most risk: mutations, cache invalidation, permission gating, forms, and real workflows.

## What Is Working Well

- `packages/web/src/App.tsx` uses `React.lazy` for most tabs, so FTO, PORT, reports, tools, logs, admin, and dashboards are split from the initial source graph.
- `@tanstack/react-query` is used consistently for server state instead of ad hoc `useEffect` fetching.
- Server-side caching exists in `packages/api/src/services/CachingService.ts`, including promise sharing for concurrent identical reads.
- API routes expose JSON schemas through Fastify, which creates a path toward generated clients and contract tests.
- UI primitives exist under `packages/web/src/components/ui`, which is a good base for a design system.
- The dashboard/log query experience is already separated into a reusable LogQL package.

## Priority Findings

### 1. Shared Types And Business Rules Are Duplicated

Evidence:

- `packages/types/src/index.ts` defines the core domain types.
- `packages/web/src/types.ts` duplicates many of those same types and also defines `RANK_ORDER`, rank sets, cert columns, promotion rules, and eligibility helpers.
- `packages/api/src/rules/eligibility.ts` has its own `RANK_ORDER`, rank sets, and eligibility rules.
- `packages/web/src/pages/ToolsPage.tsx` and `packages/web/src/pages/AdminPage.tsx` define additional local rank sets.

Risk:

- Server and frontend behavior can drift. A rank, certification, or promotion rule can be updated in one place and silently stay stale in another.
- Tests currently cover API eligibility but not equivalence between frontend and backend rules.

Recommendation:

- Move shared constants and pure domain helpers into `@gd-db/types` or a new `@gd-db/domain` package:
  - `RANK_ORDER`
  - rank sets
  - `CERT_COLUMNS`
  - `PROMOTION_RULES`
  - `getPromotionEligibility`
  - `getPromotionWarnings`
  - certification and FTO eligibility helpers
- Replace `packages/web/src/types.ts` with re-exports from the shared package plus frontend-only view types where needed.
- Add tests that prove API and frontend import the same rule source, rather than maintaining parallel rule tables.

### 2. Components Are Too Large And Carry Too Many Responsibilities

Evidence:

- `packages/web/src/components/OfficerTable.tsx`: 1021 lines
- `packages/web/src/pages/AdminPage.tsx`: 1318 lines
- `packages/web/src/pages/FTOPage.tsx`: 919 lines
- `packages/web/src/pages/PortPage.tsx`: 787 lines
- `packages/web/src/pages/LogPage.tsx`: 690 lines
- `packages/web/src/components/OfficerPanel.tsx`: 638 lines
- Dashboard editor/card components are also large: `PanelEditorDialog.tsx` is 561 lines and `PanelCard.tsx` is 448 lines.

Risk:

- Harder to test because business logic, mutation side effects, modal state, filtering, sorting, and markup are coupled.
- Reuse is limited. For example, officer mutation invalidation logic appears in multiple places instead of being a stable hook.
- Future UI changes become riskier because edits touch broad files with many behaviors.

Recommendation:

- Move to feature modules, for example:

```text
packages/web/src/features/officers/
  api.ts
  queryKeys.ts
  hooks.ts
  mutations.ts
  components/
  table/
  dialogs/
  tests/
```

- Extract headless hooks before changing visual structure:
  - `useOfficersQuery`
  - `useOfficerMutations`
  - `useOfficerSelection`
  - `useOfficerTableGrouping`
  - `useOfficerRowActions`
  - `useDashboardPanelQuery`
  - `useLogQueryHistory`
- Split large files around natural boundaries: table shell, row, context menu, dialogs, filter bar, data hooks.

### 3. Query Keys And Invalidations Are Repeated By Hand

Evidence:

- Query keys such as `['officers']`, `['reports']`, `['fto']`, `['port']`, `['terminations']`, and `['transfers']` are repeated throughout pages and components.
- Mutation success handlers manually invalidate related resources in many locations.
- `useRosterSocket` maps database table names to a small set of query keys.

Risk:

- Easy to miss a dependent query. For example, officer changes can affect officers, reports, FTO, PORT, dashboards, notes, misconduct records, transfers, terminations, and panel data depending on the action.
- Refactoring query keys later will be noisy.
- Some views can be fresh for the tab that performed the mutation but stale in another logged-in client.

Recommendation:

- Introduce a query key factory:

```ts
export const queryKeys = {
  officers: {
    all: ['officers'] as const,
    allDivisions: ['officers', 'all'] as const,
    notes: (id: number) => ['officer-notes', id] as const,
    misconduct: (id: number) => ['misconduct-records', id] as const,
  },
  reports: {
    all: ['reports'] as const,
    promotions: ['reports', 'promotions'] as const,
    certsBreakdown: ['reports', 'certs-breakdown'] as const,
    inCity: ['reports', 'in-city'] as const,
  },
  port: {
    all: ['port'] as const,
    callsigns: ['port', 'callsigns'] as const,
    activeTrials: ['port', 'trials', 'active'] as const,
  },
};
```

- Centralize mutation invalidation in feature hooks, for example `usePromoteOfficerMutation`, `useTerminateOfficerMutation`, and `useUpdateOfficerMutation`.
- Prefer domain-level invalidation helpers such as `invalidateOfficerDerivedQueries(qc, officerId)` instead of open-coded lists.

### 4. WebSocket Cache Invalidation Needs Hardening

Evidence:

- `packages/web/src/hooks/useRosterSocket.ts` reconnects every second after close.
- The cleanup closes the WebSocket, but `onclose` can still schedule a reconnect after unmount because there is no `disposed` flag.
- The table-to-query-key map only covers:
  - `officers -> ['officers']`
  - `port_trials -> ['port']`
  - `fto_records -> ['fto']`
- Database triggers in `packages/db/migrations/002_notify_triggers.up.sql` only notify `officers`, `port_trials`, and `fto_records`.
- React Query default `staleTime` is `Infinity` in `packages/web/src/lib/queryClient.ts`.

Risk:

- React StrictMode, logout, or remounts can leave a reconnect loop behind.
- Since most queries never become stale automatically, missing WebSocket events can keep data stale indefinitely.
- Derived queries such as `terminations`, `transfers`, reports, admin user lists, notes, misconduct, and dashboard data need a clearer freshness strategy.

Recommendation:

- Fix the reconnect lifecycle:

```ts
let disposed = false;

ws.onclose = () => {
  if (disposed) return;
  setStatus('closed');
  reconnectTimer = setTimeout(connect, 1000);
};

return () => {
  disposed = true;
  clearTimeout(reconnectTimer);
  ws?.close();
};
```

- Include semantic invalidation hints in WebSocket payloads, for example:

```json
{ "type": "resource_changed", "resources": ["officers", "reports", "terminations"] }
```

- Keep a bounded fallback for important queries, even if WebSockets are expected to work:
  - Use finite `staleTime` for non-roster resources.
  - Consider `refetchOnReconnect: true`.
  - Use low-frequency polling for admin counts or alert notifications if freshness matters.

### 5. Lazy Loading Is Partly Undercut By Immediate Prefetching

Evidence:

- `App.tsx` lazy-loads tab components, but `usePrefetchTabs` immediately prefetches FTO, PORT callsigns, PORT trials, terminations, transfers, and promotion reports after authentication.
- Build output shows effective route-level splitting for lazy tabs, but the authenticated startup still initiates several background API requests.

Risk:

- Login-to-usable time can be slower on weak networks or when API/database latency is high.
- Data for tabs the user never opens still consumes API/server cache capacity.

Recommendation:

- Move from immediate prefetch to intent-based prefetch:
  - Prefetch on tab hover/focus.
  - Prefetch after idle using `requestIdleCallback`.
  - Prefetch only the highest-probability next tabs.
  - Make admin-only prefetch role-aware.
- Keep dashboards lazy. The dashboard chunk is large because it includes Recharts and editor/query UI; it should remain isolated from the main officer workflow.
- Consider lazy-loading heavy officer dialogs such as `HireModal`, `OfficerPanel`, and termination/reinstate flows if initial bundle size becomes a problem.

### 6. Data Persistence Is Minimal

Evidence:

- PocketBase persists auth.
- LogQL query history is stored in `sessionStorage`.
- Active tab, dashboard selection, log filters, table settings, page numbers, and form drafts are not persisted.
- There is no React Query persistence.

Risk:

- Refreshing the page loses the user's working context.
- There is no shareable URL state for tabs or filters.
- Every fresh page load rehydrates from the network even for stable reference data.

Recommendation:

- Add URL state first for navigation and filters:
  - active tab
  - log query
  - log filters
  - dashboard id
  - table filters/sort/page
- Add local persistence only for user preferences:
  - visible columns
  - density
  - last selected dashboard
  - dismissed UI state
- Consider `@tanstack/react-query-persist-client` for low-volatility data, but clear persisted query data on logout or auth change.

### 7. API Client Is Typed But Not Contract-Safe At Runtime

Evidence:

- `packages/web/src/lib/api.ts` is a 405-line hand-written API client.
- The client has TypeScript return types, but does not validate response shape at runtime.
- The API already has Fastify JSON schemas and Swagger setup.
- `request` handles `401` by clearing auth and calling `window.location.reload()`.
- `request` does not accept React Query abort signals.

Risk:

- API/frontend contracts can drift until a runtime error appears in a component.
- Reloading on auth failure makes behavior harder to test and can discard useful UI state.
- Long-running query requests are not cancelled when components unmount or query keys change.

Recommendation:

- Generate a typed client from OpenAPI, or define shared runtime schemas with TypeBox/Zod and infer both route and client types.
- Replace `window.location.reload()` with an auth event or `logout()` path that clears query state and returns to the login screen.
- Thread `AbortSignal` through React Query query functions:

```ts
useQuery({
  queryKey: queryKeys.officers.all,
  queryFn: ({ signal }) => api.getOfficers({ signal }),
});
```

- Introduce an `ApiError` class with `status`, `message`, and optional `details`.

### 8. Frontend Test Coverage Is Too Thin For The Risk Surface

Evidence:

- Current frontend tests cover:
  - `dates`
  - `DaysBadge`
  - `PageStatus`
- There are no frontend tests for:
  - officer mutation workflows
  - query invalidation
  - permission gating
  - form validation
  - WebSocket reconnect/invalidation
  - log query UI
  - dashboard panel rendering
  - tab navigation
- Root `package.json` has `lint: pnpm -r lint`, but workspace packages do not define `lint` scripts.

Risk:

- The highest-change, highest-risk code has the least coverage.
- Hook dependency exceptions can hide stale closure bugs.
- Refactors will be slower because there are few guardrails.

Recommendation:

- Add test utilities:
  - `renderWithProviders`
  - test `QueryClient`
  - mock auth provider
  - API mock layer
- Add unit tests for pure extracted hooks first, then component tests:
  - `useRosterSocket` reconnect and invalidation behavior
  - `useOfficerMutations` invalidation lists
  - `OfficerPanel` edit/save behavior
  - role gating for admin/editor/viewer
  - LogQL history and URL sync
- Add a small Playwright suite for core workflows:
  - login
  - edit officer
  - add note
  - promote/demote
  - view logs
  - dashboard panel renders
- Add ESLint and make the root `lint` script real.

### 9. Design System Usage Is Inconsistent

Evidence:

- UI primitives exist, but pages still use many inline class strings, custom buttons, manual SVGs, and symbolic text icons.
- `LogPage.tsx` uses inline SVG icons even though `lucide-react` is already available.
- `OfficerTable.tsx` uses custom portal context menu logic.
- Layout shells, page headers, toolbars, filter rows, empty states, and table action patterns are repeated in page files.

Risk:

- Visual consistency depends on each page author remembering the same class combinations.
- Accessibility work is spread across feature files instead of built into primitives.
- Mobile and narrow viewport behavior is not enforced centrally.

Recommendation:

- Build a small set of product primitives:
  - `AppShell`
  - `PageHeader`
  - `Toolbar`
  - `FilterBar`
  - `DataTableShell`
  - `IconButton`
  - `EntitySheet`
  - `ConfirmAction`
  - `EmptyState`
- Use Radix primitives for menus/popovers instead of custom portal menu code where possible.
- Make the tab list horizontally scrollable or route-based so admin tabs do not overflow on smaller screens.
- Prefer lucide icons with tooltips for icon-only controls.

### 10. Table And Dashboard Performance Can Be Improved

Evidence:

- `groupByRank` in `OfficerTable.tsx` filters the full officer list once per rank.
- Officer rows render many cell components, and each editable cell owns its own mutation hook.
- `PanelCard.tsx` creates one React Query request and one relative-time interval per panel.
- Dashboard panels query `/action-logs/query` independently every 30 seconds.

Risk:

- Current performance is probably acceptable for small rosters, but scaling roster size or dashboard panel count will increase render and network cost quickly.
- Many panels can create request bursts every 30 seconds.

Recommendation:

- Make officer grouping a single-pass function and memoize it by `officers`.
- Memoize row components after extracting mutation logic out of each cell where practical.
- Consider virtualization for large officer/admin tables.
- Replace per-panel relative-time intervals with one shared time tick context.
- Add a dashboard batch endpoint that evaluates all panels for a dashboard in one request, with server-side caching keyed by dashboard id, panel query, and time window.

## Suggested Refactor Roadmap

### Phase 1: Stabilize Freshness And Contracts

- Fix `useRosterSocket` cleanup/reconnect behavior.
- Add `queryKeys` factories and invalidation helpers.
- Move shared domain constants and rules out of `packages/web/src/types.ts`.
- Make root `pnpm lint` work.

Testing to add in this phase:

- Unit tests for shared domain constants and promotion/cert eligibility helpers.
- Unit tests for `queryKeys` and invalidation helpers.
- Hook tests for `useRosterSocket`, especially reconnect, unmount cleanup, and query invalidation.
- A small contract-style test proving frontend imports shared domain rules instead of duplicated local rules.

### Phase 2: Extract Feature Hooks

- Create feature folders for officers, FTO, PORT, logs, dashboards, admin.
- Extract query and mutation hooks without changing UI.
- Add tests around extracted hooks and invalidation behavior.

Testing to add in this phase:

- Hook tests for officer mutations: update, promote, demote, flag, note, misconduct, transfer, terminate, hire, reinstate.
- Hook tests for FTO and PORT mutations.
- Unit tests for form-to-payload mappers and filter/sort helpers extracted from page components.
- MSW-backed component tests for one representative read flow and one representative write flow.

### Phase 3: Split Large Components

- Break `OfficerTable`, `AdminPage`, `FTOPage`, `PortPage`, `LogPage`, and dashboard editor/card into shell, data hooks, controls, rows, dialogs, and render-only pieces.
- Move repeated form state mapping into small pure functions with unit tests.
- Convert tab registry in `App.tsx` to a config-driven structure.

Testing to add in this phase:

- Component tests around the split render components:
  - `OfficerPanel` edit/save/cancel
  - `OfficerTable` role-gated actions
  - `HireModal` new hire and reinstate paths
  - `LogPage` filters and query execution
  - `PanelEditorDialog` preview and save
- Accessibility-oriented assertions using roles, labels, and visible text.
- Regression tests for loading, empty, and error states on each major page shell.

### Phase 4: Improve Loading And Persistence

- Replace eager tab prefetching with hover/idle/role-aware prefetching.
- Add URL-backed state for tab and filters.
- Persist user preferences separately from server data.
- Consider query persistence only for stable reference data and clear it on logout.

Testing to add in this phase:

- Unit tests for URL state parse/serialize helpers.
- Component tests proving tab, filter, query, and dashboard state round-trip through the URL.
- Tests for persisted preferences, including corrupt storage fallback and logout clearing where relevant.
- Tests for hover/idle prefetch behavior using fake timers.

### Phase 5: Broaden Tests And UX Hardening

- Add Testing Library coverage for core forms and permission states.
- Add Playwright coverage for main operator workflows.
- Add visual/responsive checks for tab overflow, dense tables, sheets, and dashboard panels.

Testing to add in this phase:

- Playwright smoke flows:
  - login and approval states
  - officer edit
  - officer note or flag
  - logs query
  - dashboard panel render
- Responsive checks for narrow and desktop viewports.
- Optional visual snapshots for dashboard panels and dense table layouts if the UI starts changing frequently.

## Testing-First Refactor Structure

The safest way to combine the testing work with the refactor is to avoid writing a huge test suite against the current large components. Instead, add tests exactly where they reduce refactor risk.

Use this sequence:

1. Add test infrastructure.
2. Extract pure helpers and test them.
3. Extract query keys, invalidation helpers, and feature hooks.
4. Test those hooks.
5. Split components while preserving tested hooks and helpers.
6. Add focused component tests around the new smaller components.
7. Add Playwright flows only after the core component behavior is stable.

This avoids brittle tests against the current 700 to 1300 line files while still creating guardrails before the risky edits.

### Characterization Tests Before Big Refactors

Before splitting a large page or component, add characterization tests that describe the current externally visible behavior. These tests should not encode the current internal structure; they should protect what users and the API contract rely on.

For each large refactor, create a short behavior checklist first:

- What data is fetched on first render?
- What loading, empty, and error states appear?
- What controls are visible for admin, editor, and viewer?
- What happens when a user performs the main action?
- Which API request is sent?
- Which query keys are invalidated or updated?
- What visible state changes after success?
- What visible error appears after failure?

Only then split the component. The goal is not perfect coverage before refactoring. The goal is to lock down the behavior most likely to regress.

Good characterization tests for current large surfaces:

- `OfficerTable`:
  - renders active officers grouped by rank
  - hides admin-only actions from editor/viewer
  - opens officer details from an officer row/name
  - promote sends the correct API request and invalidates officers/reports
  - terminate invalidates officers, terminations, reports, and FTO
  - failed officer load shows the API connection error state
- `OfficerPanel`:
  - opens with the selected officer details
  - edit/save sends the expected patch payload
  - successful save updates the visible selected officer
  - note and misconduct sections load when an officer is selected
- `AdminPage`:
  - admin user can see pending approvals, invitations, users, API keys, and cleanup sections
  - approve/reject user actions call the expected endpoints and refresh pending/all user queries
  - non-admin users should not be able to reach the page through the app shell
- `FTOPage`:
  - records load and render
  - eligibility filters show the expected candidates
  - role updates send the expected payload and invalidate FTO/officer data
- `PortPage`:
  - callsigns and active trials load
  - assign/release callsign updates PORT callsign queries
  - start/end trial invalidates PORT and officer data
- `LogPage`:
  - stream filters call `GET /action-logs` with expected params
  - LogQL query calls `POST /action-logs/query`
  - invalid query disables execution or shows parse feedback
  - history deduplicates and restores selected queries
- `DashboardsPage` and dashboard components:
  - dashboard list loads
  - selecting a dashboard loads its panels
  - panel preview calls the query endpoint with the selected time window
  - panel save sends normalized options
  - alert notifications show unread state

### Refactor Safety Rules

Use these rules during large frontend refactors:

- Do not combine behavior changes with structural moves unless the behavior change is deliberately called out.
- Keep public component props stable until tests around the replacement exist.
- Move code first, rename second, redesign third.
- If a test needs deep mocking of internals, extract a pure helper or hook instead and test that boundary.
- Prefer testing visible outcomes and fetch requests over testing component state.
- Keep one old/new comparison path where possible: render the same fixture before and after extraction and expect the same visible output.
- Run `pnpm --filter @gd-db/web test` after each extraction step, not only at the end.
- Run `pnpm --filter @gd-db/web build` after any route, lazy import, or shared-type change.

### Definition Of Done For A Big Refactor

A large refactor should be considered done only when:

- Existing characterization tests still pass.
- New extracted helpers/hooks have focused unit or hook tests.
- The main component has at least one user-facing component test for the primary workflow.
- Loading, empty, error, and permission states are still covered for the affected feature.
- React Query invalidation is tested at the hook/helper level.
- The frontend build passes.
- The PR or commit notes list any intentional behavior changes separately from pure refactor work.

### Proposed Test Folder Layout

Use feature-local tests for behavior owned by a feature, and shared test utilities for factories/providers.

```text
packages/web/src/test/
  factories/
    officers.ts
    dashboards.ts
    actionLogs.ts
  msw/
    handlers.ts
    server.ts
  renderWithProviders.tsx
  queryClient.ts

packages/web/src/features/officers/
  queryKeys.ts
  invalidation.ts
  hooks.ts
  mappers.ts
  __tests__/
    queryKeys.test.ts
    invalidation.test.ts
    hooks.test.tsx
    mappers.test.ts

packages/web/src/features/officers/components/
  OfficerPanel.tsx
  OfficerTable.tsx
  __tests__/
    OfficerPanel.test.tsx
    OfficerTable.test.tsx
```

For existing files that have not moved yet, keep tests next to the current code. When the feature moves, move the tests with it.

### Test Gates Per Refactor PR

Each refactor PR should have a small explicit test gate:

- Pure helper PR: unit tests must cover normal, empty, and edge cases.
- Hook PR: hook tests must cover success, failure, and invalidation.
- Component split PR: component tests must cover the primary user action and role visibility.
- Data/persistence PR: tests must cover parse, serialize, restore, and corrupt storage fallback.
- Playwright PR: one happy path per workflow, not every edge case.

### First Three Implementation PRs

Start here:

1. Test infrastructure PR:
   - Add `@testing-library/user-event` and MSW.
   - Add `renderWithProviders`, factories, and MSW setup.
   - Add scripts for `test:coverage`.

2. Freshness and contracts PR:
   - Add `queryKeys`.
   - Add invalidation helpers.
   - Fix `useRosterSocket` cleanup.
   - Add tests for all three.

3. Officer feature extraction PR:
   - Extract officer form mappers and mutation hooks.
   - Add tests for mappers and mutation invalidation.
   - Keep UI mostly unchanged.

After those three, splitting `OfficerTable` and `OfficerPanel` becomes much lower risk because the important data and mutation behavior is already covered.

## Incremental Task Breakdown

Use this as the working backlog. Each task should be small enough to complete, test, and review independently.

### Phase 0: Baseline And Tooling

- [x] Add `@testing-library/user-event` to `@gd-db/web`.
- [x] Add MSW to `@gd-db/web`.
- [x] Add `test:coverage` script to `packages/web/package.json`.
- [x] Create `packages/web/src/test/renderWithProviders.tsx`.
- [x] Create a test `QueryClient` helper with retries disabled.
- [x] Create officer, user, dashboard, and action log test factories.
- [x] Create MSW server setup and initial handlers for core endpoints.
- [x] Update `packages/web/src/test-setup.ts` to start/reset/stop MSW.
- [x] Add one simple MSW-backed smoke test to prove test infrastructure works.
- [x] Add ESLint dependencies and config for the workspace.
- [x] Add package-level `lint` scripts so root `pnpm lint` works.

Exit criteria:

- `pnpm --filter @gd-db/web test` passes.
- `pnpm --filter @gd-db/web build` passes.
- `pnpm lint` runs meaningful checks instead of failing because scripts are missing.

### Phase 1: Freshness, Query Keys, And Shared Rules

- [x] Create `packages/web/src/lib/queryKeys.ts`.
- [x] Add query key factories for officers, reports, FTO, PORT, transfers, terminations, users, logs, dashboards, notifications, and API keys.
- [x] Create invalidation helpers for officer-derived data.
- [x] Replace query keys in `useRosterSocket` with query key factory usage.
- [x] Replace query keys in `OfficerTable` mutation handlers.
- [x] Replace query keys in `OfficerPanel` mutation handlers.
- [x] Replace query keys in FTO and PORT pages.
- [x] Replace query keys in reports, logs, dashboards, and admin pages.
- [x] Add tests for query key factory output.
- [x] Add tests for invalidation helpers using a mocked or real `QueryClient`.
- [x] Fix `useRosterSocket` reconnect cleanup with a disposed flag.
- [x] Add hook tests for WebSocket connect, message invalidation, reconnect, and unmount cleanup.
- [x] Move duplicated rank and eligibility constants from frontend into `@gd-db/types` or a new domain package.
- [x] Update API and frontend imports to use the shared rule source.
- [x] Add unit tests for shared promotion and certification eligibility helpers.
- [x] Remove duplicated local rank sets from `ToolsPage` and `AdminPage`.

Exit criteria:

- WebSocket lifecycle behavior is tested.
- Query invalidation behavior is centralized and tested.
- Frontend and backend no longer maintain separate promotion/rank rule tables.

### Phase 2: Officer Feature Extraction

- [x] Create `packages/web/src/features/officers/`.
- [ ] Move officer query keys and invalidation helpers into the officer feature if that becomes the preferred layout.
- [x] Extract officer factories or mappers from `OfficerPanel`.
- [x] Add unit tests for `officerToEditState`.
- [x] Add unit tests for edit form to API payload mapping.
- [x] Extract `groupByRank` into a pure helper.
- [x] Rewrite `groupByRank` as a single-pass grouping function.
- [x] Add unit tests for rank grouping and officer sorting.
- [x] Extract `useOfficersQuery`.
- [x] Extract `useOfficerPanelQueries`.
- [x] Extract `useOfficerMutations`.
- [x] Add hook tests for update, promote, demote, flag, unflag, add note, misconduct, transfer, terminate, hire, and reinstate invalidation.
- [x] Add an MSW-backed component characterization test for `OfficerPanel` edit and save.
- [x] Add an MSW-backed component characterization test for `OfficerTable` loading, error, and grouped render.

Exit criteria:

- Officer data and mutation behavior is covered before major UI splitting.
- `OfficerTable` can be split without duplicating mutation logic.

### Phase 3: Officer UI Split

- [x] Move promotion modal into its own component file.
- [x] Move demotion modal into its own component file.
- [x] Move misconduct modal into its own component file.
- [x] Move row context menu into its own component file.
- [x] Move officer row into its own component file.
- [x] Move rank header/drop zone into its own component file.
- [x] Keep `OfficerTable` as a shell that composes data hooks and extracted components.
- [x] Add component tests for role-gated officer actions.
- [x] Add component tests for opening and closing officer details.
- [x] Add component tests for successful mutation visible updates.
- [x] Add component tests for mutation error display if an error UI exists; otherwise add a minimal error path first.
- [ ] Review mobile/narrow behavior for the officer table and tab list.

Exit criteria:

- `OfficerTable.tsx` is substantially smaller and mostly orchestration.
- Existing characterization tests still pass.
- Primary officer workflows remain covered.

### Phase 4: Admin, FTO, And PORT Initial Boundaries

Status note:

The first pass moved the route-level pages into feature folders and extracted hooks/helpers, but it did not yet make the resulting section files small or composable enough. `AdminSections.tsx`, `FTOSections.tsx`, and `PortSections.tsx` still carry modal markup, section layout, mutation wiring, and dense table/form rendering. The follow-up phases below track the deeper split into focused components, modals, and sections.

Testing rule for phases 4.1 through 5.4:

Each extracted component or section should receive focused unit/component coverage in the same phase that creates it. Pure helpers should get unit tests. Interactive components, modals, tables, and sections should get React Testing Library coverage for render states, important user actions, disabled/error states, and emitted callbacks or mutations. Do not defer all tests to a later cleanup phase.

- [x] Create feature folders for admin, FTO, and PORT.
- [x] Extract admin user approval hooks.
- [x] Extract invitation hooks.
- [x] Extract API key hooks.
- [x] Extract admin officer cleanup hooks.
- [x] Add tests for approve, reject, update user, invite, revoke invite, create key, revoke key, and delete officer invalidation.
- [x] Extract FTO filter/sort helpers.
- [x] Extract FTO mutation hooks.
- [x] Add tests for FTO role update payloads and invalidation.
- [x] Extract PORT callsign helpers and hooks.
- [x] Extract PORT trial hooks.
- [x] Add tests for assign/release callsign and start/end trial invalidation.
- [x] Move `AdminPage` into an admin feature shell.
- [x] Move `FTOPage` into an FTO feature shell.
- [x] Move `PortPage` into a PORT feature shell.

Exit criteria:

- Admin, FTO, and PORT pages have route-level feature boundaries.
- Their write flows have hook tests before deeper UI splitting.

### Phase 4.1: Admin Composability Split

- [x] Create `packages/web/src/features/admin/components/` for admin-specific presentational components.
- [x] Create `packages/web/src/features/admin/sections/` for tab/section-level composition.
- [x] Extract pending approval UI into `PendingApprovalsSection`.
- [x] Move Discord approval modal into `ApproveDiscordModal`.
- [x] Add component tests for pending approval empty state, direct invite approval, reject confirmation, and Discord approval submission.
- [x] Extract user management UI into `UserManagementSection`.
- [x] Extract invite creation/list/revoke UI into `InvitesSection`.
- [x] Extract API key creation/list/revoke UI into `ApiKeysSection`.
- [x] Extract officer cleanup UI into `OfficerCleanupSection`.
- [x] Move remaining admin modals into their own component files, including user edit, invite, API key, and officer cleanup dialogs.
- [x] Add focused tests as each admin component/section is extracted.
- [x] Keep `AdminSections.tsx` as a thin tab/page composer that imports hooks and sections.
- [x] Add component tests for pending approval, invite revoke, user edit/delete, API key create/revoke, and officer cleanup flows.

Exit criteria:

- `AdminSections.tsx` is mostly orchestration and no longer owns modal internals.
- Each admin section has one primary responsibility and can be tested independently.
- Admin hook tests continue to cover invalidation and mutation payload behavior.

### Phase 4.2: FTO Composability Split

- [x] Create `packages/web/src/features/fto/components/` for table cells, rows, modals, and small controls.
- [x] Create `packages/web/src/features/fto/sections/` for summary, filters, table, and assignment flows.
- [x] Extract FTO summary cards into `FTOSummarySection`.
- [x] Extract filtering/sorting controls into `FTOFilters`.
- [x] Extract the FTO table into `FTOTableSection`, `FTOTableRow`, reusable sort headers, date cells, and role controls.
- [x] Move add/remove/edit external officer dialogs into separate component files.
- [x] Add focused tests as each FTO component/section is extracted.
- [x] Keep `FTOSections.tsx` as the page-level data and section composer.
- [x] Add component tests for filters, sorting, role updates, add/remove dialogs, and external officer edits.

Exit criteria:

- FTO table rendering and modal workflows are isolated from page orchestration.
- Role update controls have focused tests around payloads, disabled states, and mutation outcomes.
- Existing FTO helper and hook tests still pass.

### Phase 4.3: PORT Composability Split

- [x] Create `packages/web/src/features/port/components/` for callsign rows, trial rows, role cells, modals, and shared controls.
- [x] Create `packages/web/src/features/port/sections/` for callsign pool, active trials, certified officers, and start-trial workflows.
- [x] Extract callsign assignment/release UI into `CallsignPoolSection`.
- [x] Extract active trial management into `ActiveTrialsSection`.
- [x] Extract PORT-certified officer management into `PortCertifiedOfficersSection`.
- [x] Extract start-trial form into `StartTrialSection`.
- [ ] Move trial outcome, trial extension, callsign assignment, and role edit dialogs into separate component files.
- [x] Add focused tests as each PORT component/section is extracted.
- [x] Keep `PortSections.tsx` as the page-level data and section composer.
- [ ] Add component tests for callsign assignment/release, start/end/extend/fail trial flows, and PORT role updates.

Status note: the existing PORT UI has complete/terminate trial actions but no trial extension endpoint or UI. The extracted coverage includes callsign assignment/release, start trial, complete trial, terminate trial, certification removal, and PORT role updates.

Exit criteria:

- PORT callsign, trial, and certification workflows are independently readable and testable.
- `PortSections.tsx` contains only page-level state, data wiring, and section composition.
- Existing PORT helper and hook tests still pass.

### Phase 5: Logs And Dashboards Extraction

- [x] Extract LogQL query history helpers from `LogPage`.
- [x] Add unit tests for history dedupe, cap, corrupt storage fallback, and selection.
- [x] Extract log stream filter state helpers.
- [x] Add tests for filter to query-param mapping.
- [x] Extract `useActionLogsQuery`.
- [x] Extract `useLogqlQueryRunner`.
- [x] Add MSW-backed component tests for stream filters and LogQL query execution.
- [x] Extract dashboard panel query hook.
- [x] Extract dashboard panel option builders.
- [x] Add unit tests for panel option normalization.
- [x] Add component tests for `PanelEditorDialog` preview and save.
- [x] Add component tests for `PanelCard` loading, error, empty, and rendered preview states.
- [x] Evaluate dashboard batch endpoint feasibility for panel queries.
- [x] If accepted, add API endpoint and frontend hook for batched panel data. Not accepted for Phase 5; see evaluation below.

Exit criteria:

- Logs and dashboard behavior are covered before deeper UI changes.
- Recharts/dashboard-heavy code remains isolated from the main app bundle.

Batch endpoint evaluation:

- Current panel data calls already execute server-side through `POST /action-logs/query`, so the browser is not pulling raw action log rows for each panel.
- A batch endpoint would reduce HTTP request count, but it would still run each panel query independently unless the API adds a shared fetch window and query execution fan-out.
- Shared-window batching is feasible but should be a backend performance task, not a frontend refactor task, because it needs endpoint design, authorization checks, partial-failure response shape, and API tests.
- Decision for Phase 5: do not add the batch endpoint in this refactor slice. Revisit if dashboards with many panels show request overhead or duplicated `fetchForQuery` work in profiling.

### Phase 5.1: Log Page Composability Split

Why:

`LogPage.tsx` still mixes stream filters, LogQL execution, saved history, result rendering, and tab layout. Phase 5 extracted behavior and tests, but the page can now be split visually with lower risk.

- [x] Create `packages/web/src/features/log-viewer/components/` for query input wrappers, history controls, stream filter controls, and result renderers.
- [x] Create `packages/web/src/features/log-viewer/sections/` for stream logs and LogQL query sections.
- [x] Extract stream filter UI into `LogStreamFilters` (`LogStreamFiltersBar`).
- [x] Extract stream results into `LogStreamResults`.
- [x] Extract LogQL query controls into `QuerySection` (in `sections/`).
- [x] Extract saved query/history controls into `LogQueryHistory`.
- [x] Add focused tests as each log viewer component/section is extracted.
- [x] Keep `LogPage.tsx` as a tab/page composer.
- [x] Add or update component tests around tab switching, filter changes, query execution, and history selection.

Exit criteria:

- Log behavior remains covered by the existing Phase 5 tests.
- `LogPage.tsx` contains page-level composition rather than detailed form/table markup.

### Phase 5.2: Dashboard Composability Split

Why:

`PanelCard.tsx`, `PanelEditorDialog.tsx`, `AlertRuleEditor.tsx`, `AlertsSheet.tsx`, `DashboardView.tsx`, and `DashboardsPage.tsx` form another dense cluster. They combine chart/table rendering, editor forms, preview state, alert rules, and dashboard-level orchestration.

- [x] Split `PanelCard` into panel chrome, loading/error/empty states, chart renderer, table renderer, stat renderer, and export/menu controls.
- [x] Split `PanelEditorDialog` into editor shell, data source fields, visualization fields, preview pane, and validation summary.
- [x] Split `AlertRuleEditor` into rule condition fields, notification fields, threshold controls, and validation display.
- [x] Add focused tests as each dashboard component/section is extracted.
- [x] Keep dashboard page files focused on dashboard selection, layout, and data wiring.
- [x] Add component tests for extracted renderers and editor sections.

Exit criteria:

- Dashboard-heavy Recharts/editor code remains isolated from the main app bundle.
- Panel rendering and panel editing can be changed without editing one large component.

### Phase 5.3: Reports And Tools Page Split

Why:

`ReportsPage.tsx` and `ToolsPage.tsx` are large page files with multiple independent workflows. They are good candidates for the same section/component split once shared domain rules have moved out of frontend-only code.

- [x] Create feature folders for reports and tools if they are still page-only.
- [x] Split reports into focused sections for promotion, certification, transfer/termination, and other report groups.
- [x] Split tools into focused calculators/forms/results, with shared domain helpers imported from the shared package.
- [x] Move repeated form controls and result displays into local components.
- [x] Add focused tests as each reports/tools component or helper is extracted.
- [x] Add component tests for one representative report and one representative tool flow before broadening coverage.

Exit criteria:

- Reports and tools are organized around independently testable workflows.
- Domain rule logic is not redefined inside page components.

### Phase 5.4: Large Modal And Form Split

Why:

`OfficerPanel.tsx`, `HireModal.tsx`, and `components/ui/date-range-picker.tsx` are dense single files. They are not route pages, but they carry enough state and conditional UI to benefit from the same composability rule: one component file should have a clear, concise job.

- [x] Split `OfficerPanel` into details, edit form, notes, misconduct, transfer, and action sections where those boundaries are still mixed.
- [x] Split `HireModal` into applicant/officer form sections, validation helpers, submit payload mapping, and modal shell.
- [ ] Split `date-range-picker` into trigger, calendar popover, preset controls, and date serialization helpers.
- [x] Add focused tests as each modal/form component or helper is extracted.
- [x] Add focused tests for hire payload mapping, officer panel section behavior, and date range selection edge cases.

Exit criteria:

- Large modal/form components no longer require reading hundreds of lines to understand one workflow.
- Shared UI primitives stay generic, while officer-specific behavior stays in officer feature modules.

### Phase 5.5: API Client And Type Boundary Split

Why:

`packages/web/src/lib/api.ts` and `packages/web/src/types.ts` are not TSX files, but they are large enough to become hidden coupling points. This phase should follow or run alongside the UI splits when a feature needs API/type cleanup.

- [x] Move feature-specific API calls behind feature-local API modules or generated client wrappers.
- [x] Keep shared domain types and constants in `@gd-db/types` or a domain package instead of redefining them in the web app.
- [x] Keep `lib/api.ts` focused on transport, auth, and low-level request behavior.
- [x] Add contract or mapper tests where API response shape is transformed for UI use.

Exit criteria:

- Feature components import feature-level hooks/API helpers instead of a broad global client surface.
- Frontend-only types are clearly separated from shared domain contracts.

### Phase 6: Loading, Persistence, And URL State

- [ ] Design URL parameters for active tab.
- [ ] Design URL parameters for log stream filters and LogQL query.
- [ ] Design URL parameters for dashboard selection.
- [ ] Design URL parameters for table sort/filter/page state where useful.
- [ ] Add parse/serialize helpers for URL state.
- [ ] Add unit tests for URL state helpers.
- [ ] Replace eager tab prefetch with hover/focus prefetch.
- [ ] Add idle prefetch for low-priority tabs.
- [ ] Add tests for hover/focus/idle prefetch behavior with fake timers.
- [ ] Add local preference storage helper for UI preferences.
- [ ] Add corrupt storage fallback tests.
- [ ] Clear persisted query/user-specific state on logout or auth change where required.
- [ ] Add tests for logout clearing behavior.

Exit criteria:

- Refreshing the app preserves intentional navigation/filter state.
- Prefetching is role-aware and intent-based.
- Persistence has tests for restore and failure cases.

### Phase 7: Design System Consolidation

- [ ] Add `AppShell`.
- [ ] Add `PageHeader`.
- [ ] Add `Toolbar`.
- [ ] Add `FilterBar`.
- [ ] Add `DataTableShell`.
- [ ] Add `IconButton`.
- [ ] Add `EntitySheet`.
- [ ] Add `ConfirmAction`.
- [ ] Add `EmptyState`.
- [ ] Replace inline SVG controls with lucide icons where available.
- [ ] Replace custom context menus with Radix menu/popover primitives where appropriate.
- [ ] Make tab navigation horizontally scrollable or route-backed.
- [ ] Add component tests for shared primitives where behavior matters.
- [ ] Add responsive checks for app shell, tabs, dense tables, sheets, and dashboard panels.

Exit criteria:

- Repeated layout/control patterns use shared primitives.
- Accessibility behavior is handled centrally where possible.

### Phase 8: Browser Flow Coverage

- [ ] Add Playwright config for `@gd-db/web`.
- [ ] Add a mock-data startup path for Playwright, preferably MSW-backed.
- [ ] Add login and approval state flow.
- [ ] Add officer edit flow.
- [ ] Add officer note or flag flow.
- [ ] Add logs query flow.
- [ ] Add dashboard panel render flow.
- [ ] Add desktop and narrow viewport runs for the core flows.
- [ ] Add CI script for Playwright, even if it is initially optional/manual.

Exit criteria:

- Main operator workflows are covered in a real browser.
- Unit/component tests still carry most edge cases, so Playwright remains small and stable.

## High-Impact Quick Wins

1. Fix WebSocket reconnect cleanup.
2. Add `queryKeys.ts` and replace string query keys incrementally.
3. Replace duplicated rank/cert/promotion constants with shared imports.
4. Extract officer mutation hooks from `OfficerTable.tsx`.
5. Add tests for one complete mutation flow, including invalidation.
6. Change eager tab prefetch to hover or idle prefetch.
7. Add ESLint so `pnpm lint` is meaningful.

## Frontend Testing Strategy

The best fit for this codebase is a layered test suite. Keep most tests fast and local with Vitest and Testing Library, then add a smaller number of browser-level Playwright flows for the workflows that must not break.

### Recommended Tooling

Use these tools:

- Vitest for unit and component tests. It is already installed and configured.
- React Testing Library for component behavior tests. It is already installed.
- `@testing-library/user-event` for realistic user interactions. Add this dependency.
- MSW for API mocking at the fetch boundary. Add this dependency.
- Playwright for full browser flows. Add this dependency after the unit/component layer is useful.

Recommended package additions:

```bash
pnpm --filter @gd-db/web add -D @testing-library/user-event msw @playwright/test
```

### Test Pyramid For This App

Target distribution:

- 55 percent pure unit tests for domain helpers, data transforms, URL state, query key factories, and form mappers.
- 30 percent component tests for forms, tables, sheets, dialogs, role-gated controls, loading states, and mutation behavior.
- 10 percent integration tests with mocked API/WebSocket behavior.
- 5 percent Playwright flows for the main user journeys.

This keeps the suite fast while still covering real user workflows.

### Unit Tests

Unit tests should cover pure code with no React rendering. These are the cheapest tests and should be added first when extracting reusable logic.

Good unit test targets:

- `queryKeys` factory output
- invalidation helper behavior using a mocked `QueryClient`
- `groupByRank` and officer sorting
- promotion eligibility and warnings after moving them to shared domain code
- `officerToEditState` and form-to-payload mappers
- dashboard time window helpers in `dashboardTypes.ts`
- LogQL history helpers after extracting them from `LogPage.tsx`
- `timeWindowToRange` using fake timers

Example:

```ts
describe('groupOfficersByRank', () => {
  it('groups officers by configured rank order and sorts each rank by name', () => {
    const grouped = groupOfficersByRank([
      officer({ id: 2, rank: 'Constable', name: 'Zed' }),
      officer({ id: 1, rank: 'Constable', name: 'Adam' }),
      officer({ id: 3, rank: 'Sergeant', name: 'Sam' }),
    ]);

    expect([...grouped.keys()]).toEqual(['Sergeant', 'Constable']);
    expect(grouped.get('Constable')?.map((o) => o.name)).toEqual(['Adam', 'Zed']);
  });
});
```

### Component Tests

Component tests should render components with providers and assert user-visible behavior, not implementation details.

Create a shared test utility:

```text
packages/web/src/test/
  factories.ts
  renderWithProviders.tsx
  server.ts
  handlers.ts
```

`renderWithProviders` should include:

- a fresh `QueryClient` per test
- `QueryClientProvider`
- auth context or auth mock
- `TooltipProvider` if components require it
- route/history setup once URL state is introduced

High-value component tests:

- `OfficerPanel`:
  - opens with officer details
  - edit mode populates fields
  - save sends the correct patch payload
  - cache updates selected officer and invalidates derived queries
  - viewer cannot edit
- `OfficerTable` after extracting hooks:
  - renders officers grouped by rank
  - admin sees hire/terminate/transfer actions
  - editor sees edit actions but not admin-only actions
  - viewer cannot mutate cells
  - loading and error states render correctly
- `HireModal`:
  - validates required fields
  - supports new hire and reinstate paths
  - certification defaults are correct
- `LogPage`:
  - filters call the API with correct query params
  - query history is stored and selected
  - invalid LogQL disables run
- `PanelEditorDialog`:
  - debounced preview request runs for valid queries
  - available fields populate from preview data
  - save sends normalized panel options
- `Tabs/App`:
  - unauthenticated users see login
  - pending users see pending approval
  - admin-only tabs are hidden for non-admin roles

Prefer assertions like:

```ts
expect(screen.getByRole('button', { name: /save/i })).toBeEnabled();
await user.click(screen.getByRole('button', { name: /save/i }));
expect(await screen.findByText(/saved/i)).toBeInTheDocument();
```

Avoid assertions like:

```ts
expect(container.querySelector('.text-amber-400')).not.toBeNull();
```

### API Mocking

Use MSW instead of mocking `api` imports directly for most component tests. This keeps tests close to production because components still call `fetch` through `lib/api.ts`.

Recommended handlers:

- `GET /api/officers`
- `PATCH /api/officers/:id`
- `POST /api/officers/:id/promote`
- `GET /api/reports/promotions`
- `GET /api/officers/terminations`
- `GET /api/action-logs`
- `POST /api/action-logs/query`
- dashboard panel endpoints
- user and invitation admin endpoints

Keep factories small:

```ts
export function officer(overrides: Partial<Officer> = {}): Officer {
  return {
    id: 1,
    steamName: null,
    name: 'Alex Smith',
    callsign: null,
    rank: 'Constable',
    division: 'GD',
    licenceClass: 'Bronze',
    certifications: emptyCertifications(),
    misconduct: {
      latestMisconductDate: null,
      onLeave: false,
      hoursWarningLetterSent: false,
      hoursWarningDate: null,
    },
    promotion: {
      lastPromotionDate: '2026-04-01',
      daysSinceLastPromotion: 31,
      divisionJoinDate: '2026-04-01',
      rankRestrictionReason: null,
    },
    flag: { flagged: false, flagNote: null, flagDate: null },
    notes: '',
    ...overrides,
  };
}
```

### Hook Tests

After extracting feature hooks, test them directly with `renderHook`.

High-value hook tests:

- `useRosterSocket`:
  - connects with auth token
  - invalidates expected query keys for roster messages
  - invalidates notification queries for alert messages
  - does not reconnect after unmount
  - reconnects after unexpected close
- `useOfficerMutations`:
  - promote invalidates officers and reports
  - terminate invalidates officers, terminations, reports, and FTO
  - transfer invalidates officers, transfers, and reports
  - update patches officer cache optimistically or on success
- `useLogQueryHistory`:
  - deduplicates history
  - caps history at 50 entries
  - tolerates corrupt storage

### Flow Tests With Playwright

Use Playwright for a small set of core workflows only. These should run against the Vite app with mocked API responses, not necessarily a real database.

Recommended first flows:

1. Login gate:
   - unauthenticated user sees login
   - approved admin sees app shell and admin tabs
   - pending user sees pending approval
2. Officer edit:
   - open an officer
   - edit rank/callsign/LOA
   - save
   - table reflects updated data
3. Officer action:
   - add note or flag officer
   - verify panel/log-visible state updates
4. Logs:
   - open logs
   - run a LogQL query
   - see results
   - query persists in history
5. Dashboard:
   - open dashboards
   - create or edit a panel
   - preview renders
   - dashboard panel renders without a blank chart

Do not overuse browser tests for every edge case. Keep edge cases in unit/component tests.

### What Not To Test Heavily

Avoid spending much time testing:

- Tailwind class names except when a class represents critical state and there is no accessible alternative.
- Radix internals.
- React Query internals.
- Exact chart SVG path output from Recharts.
- Implementation details such as local state variable names.

Test what the user can observe or what the app must guarantee.

### Coverage Priorities

The first testing milestone should be:

- `useRosterSocket` lifecycle and invalidation tests.
- Shared domain helper tests after moving duplicated rules.
- `OfficerPanel` edit/save component test.
- One officer mutation hook test covering cache invalidation.
- `LogPage` query execution test.
- `PanelEditorDialog` preview/save test.

The second milestone should be:

- Role-gating tests for admin/editor/viewer.
- `HireModal` and reinstate workflow tests.
- Dashboard panel render tests.
- Playwright smoke flows for login, officer edit, logs, and dashboards.

### Suggested Test Scripts

Add scripts to `packages/web/package.json`:

```json
{
  "test": "vitest run",
  "test:watch": "vitest",
  "test:coverage": "vitest run --coverage",
  "test:e2e": "playwright test"
}
```

Add root scripts later:

```json
{
  "test:web": "pnpm --filter @gd-db/web test",
  "test:web:e2e": "pnpm --filter @gd-db/web test:e2e"
}
```

### Practical Sequence

Start with tests that unlock refactoring:

1. Add `renderWithProviders`, factories, and MSW setup.
2. Extract and test query keys plus invalidation helpers.
3. Test and fix `useRosterSocket`.
4. Extract officer mutation hooks and test their invalidation.
5. Add `OfficerPanel` edit/save tests.
6. Split `OfficerTable` only after those tests exist.
7. Add Playwright smoke flows once core component tests are stable.

## Notes On Current Verification

The frontend currently builds and tests pass, which is a good baseline before refactoring. The test suite is not broad enough to protect the proposed changes yet, so the safest first implementation step is to add tests around the extracted query/mutation hooks and the WebSocket lifecycle before splitting the largest UI files.
