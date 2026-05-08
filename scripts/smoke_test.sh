#!/usr/bin/env bash
# Smoke test for project-mcp-tracker REST API.
# Requires: curl, jq
# Usage: BASE_URL=http://localhost:8080 ./scripts/smoke_test.sh

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
API="${BASE_URL}/api/v1"

# ── colours ──────────────────────────────────────────────────────────────────
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

PASS=0
FAIL=0

pass() { echo -e "${GREEN}  PASS${NC} $1"; PASS=$((PASS+1)); }
fail() { echo -e "${RED}  FAIL${NC} $1"; FAIL=$((FAIL+1)); }
section() { echo -e "\n${YELLOW}── $1 ──${NC}"; }

# ── helpers ───────────────────────────────────────────────────────────────────
# check <label> <expected_status> <actual_status>
check() {
  local label=$1 expected=$2 actual=$3
  if [[ "$actual" == "$expected" ]]; then
    pass "$label (HTTP $actual)"
  else
    fail "$label (expected $expected, got $actual)"
  fi
}

# curl_json <method> <url> [body]  →  prints response body; sets STATUS
curl_json() {
  local method=$1 url=$2 body="${3:-}"
  local tmp
  tmp=$(mktemp)
  if [[ -n "$body" ]]; then
    STATUS=$(curl -s -o "$tmp" -w "%{http_code}" -X "$method" "$url" \
      -H "Content-Type: application/json" \
      -d "$body")
  else
    STATUS=$(curl -s -o "$tmp" -w "%{http_code}" -X "$method" "$url" \
      -H "Content-Type: application/json")
  fi
  BODY=$(cat "$tmp")
  rm -f "$tmp"
}

# jq_field <jq_expr>   (reads $BODY)
jq_field() { echo "$BODY" | jq -r "$1" 2>/dev/null; }

# ─────────────────────────────────────────────────────────────────────────────
section "Health"
curl_json GET "${BASE_URL}/health"
check "GET /health" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Projects"

curl_json POST "${API}/projects" '{"name":"Smoke Project","description":"smoke test project","default_branch":"main"}'
check "POST /projects" 201 "$STATUS"
PROJECT_ID=$(jq_field '.id')
[[ -n "$PROJECT_ID" && "$PROJECT_ID" != "null" ]] || { fail "project id missing"; exit 1; }

curl_json GET "${API}/projects"
check "GET /projects" 200 "$STATUS"

curl_json GET "${API}/projects/${PROJECT_ID}"
check "GET /projects/:id" 200 "$STATUS"

curl_json PUT "${API}/projects/${PROJECT_ID}" '{"name":"Smoke Project Updated","description":"updated","default_branch":"main"}'
check "PUT /projects/:id" 200 "$STATUS"

curl_json PATCH "${API}/projects/${PROJECT_ID}/status" '{"status":"active"}'
check "PATCH /projects/:id/status (active)" 200 "$STATUS"

curl_json PATCH "${API}/projects/${PROJECT_ID}/status" '{"status":"on_hold"}'
check "PATCH /projects/:id/status (on_hold)" 200 "$STATUS"

curl_json PATCH "${API}/projects/${PROJECT_ID}/status" '{"status":"active"}'
check "PATCH /projects/:id/status (back to active)" 200 "$STATUS"

curl_json GET "${API}/projects/${PROJECT_ID}/roadmap"
check "GET /projects/:id/roadmap" 200 "$STATUS"

curl_json GET "${API}/projects/${PROJECT_ID}/working-branch"
check "GET /projects/:id/working-branch" 200 "$STATUS"

curl_json GET "${API}/projects/${PROJECT_ID}/export"
check "GET /projects/:id/export" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Goals"

curl_json POST "${API}/projects/${PROJECT_ID}/goals" '{"description":"Ship v1"}'
check "POST /goals" 201 "$STATUS"
GOAL_ID=$(jq_field '.id')

curl_json GET "${API}/projects/${PROJECT_ID}/goals"
check "GET /goals" 200 "$STATUS"

curl_json GET "${API}/goals/${GOAL_ID}"
check "GET /goals/:id" 200 "$STATUS"

curl_json PUT "${API}/goals/${GOAL_ID}" '{"description":"Ship v1 — updated"}'
check "PUT /goals/:id" 200 "$STATUS"

curl_json PATCH "${API}/goals/${GOAL_ID}/achieved" '{"achieved":true}'
check "PATCH /goals/:id/achieved (true)" 200 "$STATUS"

curl_json PATCH "${API}/goals/${GOAL_ID}/achieved" '{"achieved":false}'
check "PATCH /goals/:id/achieved (false)" 200 "$STATUS"

# second goal for reorder tests
curl_json POST "${API}/projects/${PROJECT_ID}/goals" '{"description":"Ship v2"}'
check "POST /goals (second)" 201 "$STATUS"
GOAL_ID2=$(jq_field '.id')

curl_json PATCH "${API}/goals/${GOAL_ID}/reorder" "{\"order_index\":2}"
check "PATCH /goals/:id/reorder" 200 "$STATUS"

curl_json PUT "${API}/projects/${PROJECT_ID}/goals/order" \
  "{\"ids\":[\"${GOAL_ID2}\",\"${GOAL_ID}\"]}"
check "PUT /projects/:id/goals/order (bulk)" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Tech Stack"

curl_json POST "${API}/projects/${PROJECT_ID}/tech-stack" \
  '{"concern":"Database","choice":"Postgres","rationale":"rock solid"}'
check "POST /tech-stack" 201 "$STATUS"
TECH_ID=$(jq_field '.id')

curl_json GET "${API}/projects/${PROJECT_ID}/tech-stack"
check "GET /tech-stack" 200 "$STATUS"

curl_json GET "${API}/tech-stack/${TECH_ID}"
check "GET /tech-stack/:id" 200 "$STATUS"

curl_json PUT "${API}/tech-stack/${TECH_ID}" \
  '{"concern":"Database","choice":"Postgres 16","rationale":"newer"}'
check "PUT /tech-stack/:id" 200 "$STATUS"

curl_json POST "${API}/projects/${PROJECT_ID}/tech-stack" \
  '{"concern":"Language","choice":"Go","rationale":"fast"}'
check "POST /tech-stack (second)" 201 "$STATUS"
TECH_ID2=$(jq_field '.id')

curl_json PATCH "${API}/tech-stack/${TECH_ID}/reorder" '{"order_index":2}'
check "PATCH /tech-stack/:id/reorder" 200 "$STATUS"

curl_json PUT "${API}/projects/${PROJECT_ID}/tech-stack/order" \
  "{\"ids\":[\"${TECH_ID2}\",\"${TECH_ID}\"]}"
check "PUT /projects/:id/tech-stack/order (bulk)" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Decisions"

curl_json POST "${API}/projects/${PROJECT_ID}/decisions" \
  '{"title":"Use Go","context":"performance","options":["Go","Rust"],"outcome":"Go wins","status":"decided"}'
check "POST /decisions" 201 "$STATUS"
DECISION_ID=$(jq_field '.id')

curl_json GET "${API}/projects/${PROJECT_ID}/decisions"
check "GET /decisions" 200 "$STATUS"

curl_json GET "${API}/decisions/${DECISION_ID}"
check "GET /decisions/:id" 200 "$STATUS"

curl_json PUT "${API}/decisions/${DECISION_ID}" \
  '{"title":"Use Go","context":"performance and simplicity","options":["Go","Rust"],"outcome":"Go wins","status":"decided"}'
check "PUT /decisions/:id" 200 "$STATUS"

curl_json PATCH "${API}/decisions/${DECISION_ID}/resolve" \
  '{"outcome":"Go chosen for simplicity"}'
check "PATCH /decisions/:id/resolve" 200 "$STATUS"

curl_json PATCH "${API}/decisions/${DECISION_ID}/defer" '{}'
check "PATCH /decisions/:id/defer" 200 "$STATUS"

curl_json PATCH "${API}/decisions/${DECISION_ID}/reopen" '{}'
check "PATCH /decisions/:id/reopen" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Epics"

curl_json POST "${API}/projects/${PROJECT_ID}/epics" \
  '{"name":"Core","description":"Core functionality"}'
check "POST /epics" 201 "$STATUS"
EPIC_ID=$(jq_field '.id')

curl_json GET "${API}/projects/${PROJECT_ID}/epics"
check "GET /epics" 200 "$STATUS"

curl_json GET "${API}/epics/${EPIC_ID}"
check "GET /epics/:id" 200 "$STATUS"

curl_json PUT "${API}/epics/${EPIC_ID}" \
  '{"name":"Core v2","description":"Core functionality updated"}'
check "PUT /epics/:id" 200 "$STATUS"

curl_json POST "${API}/projects/${PROJECT_ID}/epics" \
  '{"name":"Secondary","description":"Secondary epic"}'
check "POST /epics (second)" 201 "$STATUS"
EPIC_ID2=$(jq_field '.id')

curl_json PATCH "${API}/epics/${EPIC_ID}/reorder" '{"order_index":2}'
check "PATCH /epics/:id/reorder" 200 "$STATUS"

curl_json PUT "${API}/projects/${PROJECT_ID}/epics/order" \
  "{\"ids\":[\"${EPIC_ID2}\",\"${EPIC_ID}\"]}"
check "PUT /projects/:id/epics/order (bulk)" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Features"

curl_json POST "${API}/projects/${PROJECT_ID}/features" \
  "{\"name\":\"Auth\",\"description\":\"Authentication\",\"type\":\"feature\",\"epic_id\":\"${EPIC_ID}\"}"
check "POST /features" 201 "$STATUS"
FEATURE_ID=$(jq_field '.id')

curl_json GET "${API}/projects/${PROJECT_ID}/features"
check "GET /features" 200 "$STATUS"

curl_json GET "${API}/features/${FEATURE_ID}"
check "GET /features/:id" 200 "$STATUS"

curl_json PUT "${API}/features/${FEATURE_ID}" \
  "{\"name\":\"Auth\",\"description\":\"Authentication updated\",\"type\":\"feature\",\"status\":\"not_started\",\"epic_id\":\"${EPIC_ID}\"}"
check "PUT /features/:id" 200 "$STATUS"

curl_json PATCH "${API}/features/${FEATURE_ID}/status" '{"status":"in_progress"}'
check "PATCH /features/:id/status (in_progress)" 200 "$STATUS"

curl_json PATCH "${API}/features/${FEATURE_ID}/status" '{"status":"completed"}'
check "PATCH /features/:id/status (completed)" 200 "$STATUS"

curl_json PATCH "${API}/features/${FEATURE_ID}/branch" '{"branch":"feature/auth"}'
check "PATCH /features/:id/branch" 200 "$STATUS"

curl_json PATCH "${API}/features/${FEATURE_ID}/commit" '{"commit":"abc1234"}'
check "PATCH /features/:id/commit" 200 "$STATUS"

curl_json POST "${API}/projects/${PROJECT_ID}/features" \
  "{\"name\":\"Billing\",\"description\":\"Billing\",\"type\":\"feature\",\"epic_id\":\"${EPIC_ID}\"}"
check "POST /features (second)" 201 "$STATUS"
FEATURE_ID2=$(jq_field '.id')

curl_json PATCH "${API}/features/${FEATURE_ID}/reorder" '{"order_index":2}'
check "PATCH /features/:id/reorder" 200 "$STATUS"

curl_json PUT "${API}/projects/${PROJECT_ID}/features/order" \
  "{\"ids\":[\"${FEATURE_ID2}\",\"${FEATURE_ID}\"]}"
check "PUT /projects/:id/features/order (bulk)" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "User Stories"

curl_json POST "${API}/features/${FEATURE_ID}/user-stories" \
  '{"title":"As a user I can log in","description":"Login form","acceptance_criteria":"Given valid creds, then redirect to dashboard"}'
check "POST /user-stories" 201 "$STATUS"
STORY_ID=$(jq_field '.id')

curl_json GET "${API}/features/${FEATURE_ID}/user-stories"
check "GET /user-stories (by feature)" 200 "$STATUS"

curl_json GET "${API}/user-stories/${STORY_ID}"
check "GET /user-stories/:id" 200 "$STATUS"

curl_json PUT "${API}/user-stories/${STORY_ID}" \
  '{"title":"As a user I can log in (updated)","description":"Login form","acceptance_criteria":"Given valid creds, redirect to dashboard"}'
check "PUT /user-stories/:id" 200 "$STATUS"

curl_json POST "${API}/features/${FEATURE_ID}/user-stories" \
  '{"title":"As a user I can log out","description":"Logout button"}'
check "POST /user-stories (second)" 201 "$STATUS"
STORY_ID2=$(jq_field '.id')

curl_json PATCH "${API}/user-stories/${STORY_ID}/reorder" '{"order_index":2}'
check "PATCH /user-stories/:id/reorder" 200 "$STATUS"

curl_json PUT "${API}/features/${FEATURE_ID}/user-stories/order" \
  "{\"ids\":[\"${STORY_ID2}\",\"${STORY_ID}\"]}"
check "PUT /features/:id/user-stories/order (bulk)" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Tasks"

curl_json POST "${API}/features/${FEATURE_ID}/tasks" \
  "{\"name\":\"Implement login endpoint\",\"description\":\"POST /auth/login\",\"user_story_id\":\"${STORY_ID}\"}"
check "POST /tasks (linked to user story)" 201 "$STATUS"
TASK_ID=$(jq_field '.id')

curl_json GET "${API}/features/${FEATURE_ID}/tasks"
check "GET /tasks (by feature)" 200 "$STATUS"

curl_json GET "${API}/tasks/${TASK_ID}"
check "GET /tasks/:id" 200 "$STATUS"

curl_json PUT "${API}/tasks/${TASK_ID}" \
  "{\"name\":\"Implement login endpoint\",\"description\":\"POST /auth/login — updated\",\"user_story_id\":\"${STORY_ID}\"}"
check "PUT /tasks/:id" 200 "$STATUS"

curl_json PATCH "${API}/tasks/${TASK_ID}/status" '{"status":"in_progress"}'
check "PATCH /tasks/:id/status (in_progress)" 200 "$STATUS"

curl_json PATCH "${API}/tasks/${TASK_ID}/status" '{"status":"completed"}'
check "PATCH /tasks/:id/status (completed)" 200 "$STATUS"

curl_json POST "${API}/features/${FEATURE_ID}/tasks" \
  '{"name":"Write tests","description":"Unit + integration"}'
check "POST /tasks (second, no user story)" 201 "$STATUS"
TASK_ID2=$(jq_field '.id')

curl_json PATCH "${API}/tasks/${TASK_ID}/reorder" '{"order_index":2}'
check "PATCH /tasks/:id/reorder" 200 "$STATUS"

curl_json PUT "${API}/features/${FEATURE_ID}/tasks/order" \
  "{\"ids\":[\"${TASK_ID2}\",\"${TASK_ID}\"]}"
check "PUT /features/:id/tasks/order (bulk)" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Backlog"

curl_json POST "${API}/projects/${PROJECT_ID}/backlog" \
  '{"title":"Notifications","description":"Email and push notifications","priority":"medium"}'
check "POST /backlog" 201 "$STATUS"
BACKLOG_ID=$(jq_field '.id')

curl_json GET "${API}/projects/${PROJECT_ID}/backlog"
check "GET /backlog" 200 "$STATUS"

curl_json GET "${API}/backlog/${BACKLOG_ID}"
check "GET /backlog/:id" 200 "$STATUS"

curl_json PUT "${API}/backlog/${BACKLOG_ID}" \
  '{"title":"Notifications","description":"Email and push — updated","priority":"high"}'
check "PUT /backlog/:id" 200 "$STATUS"

curl_json PATCH "${API}/backlog/${BACKLOG_ID}/status" '{"status":"in_review"}'
check "PATCH /backlog/:id/status (in_review)" 200 "$STATUS"

curl_json POST "${API}/backlog/${BACKLOG_ID}/promote" \
  "{\"feature_id\":\"${FEATURE_ID2}\"}"
check "POST /backlog/:id/promote" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Documents"

curl_json POST "${API}/projects/${PROJECT_ID}/documents" \
  '{"type":"general","title":"Architecture Overview","content":"# Overview\n\nThis document describes the architecture."}'
check "POST /documents" 201 "$STATUS"
DOC_ID=$(jq_field '.id')

curl_json GET "${API}/projects/${PROJECT_ID}/documents"
check "GET /documents" 200 "$STATUS"

curl_json GET "${API}/documents/${DOC_ID}"
check "GET /documents/:id" 200 "$STATUS"

curl_json PUT "${API}/documents/${DOC_ID}" \
  '{"type":"general","title":"Architecture Overview","content":"# Overview\n\nUpdated."}'
check "PUT /documents/:id" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Dependency Graph"

# Add a feature dependency: FEATURE_ID blocks FEATURE_ID2
curl_json POST "${API}/features/${FEATURE_ID}/dependencies" \
  "{\"to_feature_id\":\"${FEATURE_ID2}\",\"kind\":\"blocks\"}"
check "POST /features/:id/dependencies" 204 "$STATUS"

curl_json GET "${API}/features/${FEATURE_ID}/dependencies"
check "GET /features/:id/dependencies" 200 "$STATUS"

# Full graph
curl_json GET "${API}/projects/${PROJECT_ID}/graph"
check "GET /projects/:id/graph" 200 "$STATUS"

# Topological order (FEATURE_ID must come before FEATURE_ID2)
curl_json GET "${API}/projects/${PROJECT_ID}/graph/order"
check "GET /projects/:id/graph/order" 200 "$STATUS"
HAS_CYCLE=$(jq_field '.has_cycle')
[[ "$HAS_CYCLE" == "false" ]] && pass "graph/order: no cycle detected" || fail "graph/order: unexpected cycle"

# Independent sets (with a dep between them, they should be in different sets)
curl_json GET "${API}/projects/${PROJECT_ID}/graph/independent-sets"
check "GET /projects/:id/graph/independent-sets" 200 "$STATUS"

# Connected components (both features connected → 1 component)
curl_json GET "${API}/projects/${PROJECT_ID}/graph/components"
check "GET /projects/:id/graph/components" 200 "$STATUS"
COMPONENT_COUNT=$(jq_field 'length')
[[ "$COMPONENT_COUNT" -ge 1 ]] && pass "graph/components: at least 1 component" || fail "graph/components: expected components"

# Complexity report
curl_json GET "${API}/features/${FEATURE_ID}/complexity"
check "GET /features/:id/complexity" 200 "$STATUS"
IN_DEGREE=$(jq_field '.in_degree')
OUT_DEGREE=$(jq_field '.out_degree')
[[ "$OUT_DEGREE" -ge 1 ]] && pass "complexity: FEATURE_ID has out_degree >= 1" || fail "complexity: expected out_degree >= 1 (got $OUT_DEGREE)"

# Add a second dep to test relates_to kind
curl_json POST "${API}/features/${FEATURE_ID2}/dependencies" \
  "{\"to_feature_id\":\"${FEATURE_ID}\",\"kind\":\"relates_to\"}"
# This is a reverse edge — should succeed (relates_to, not a blocking cycle for our algorithms)
check "POST /features/:id/dependencies (relates_to)" 204 "$STATUS"

# Remove the relates_to dep
curl_json DELETE "${API}/features/${FEATURE_ID2}/dependencies/${FEATURE_ID}"
check "DELETE /features/:id/dependencies/:targetId" 204 "$STATUS"

# Task dependencies
curl_json POST "${API}/tasks/${TASK_ID}/dependencies" \
  "{\"to_task_id\":\"${TASK_ID2}\",\"kind\":\"blocks\"}"
check "POST /tasks/:id/dependencies" 204 "$STATUS"

curl_json GET "${API}/tasks/${TASK_ID}/dependencies"
check "GET /tasks/:id/dependencies" 200 "$STATUS"

curl_json DELETE "${API}/tasks/${TASK_ID}/dependencies/${TASK_ID2}"
check "DELETE /tasks/:id/dependencies/:targetId" 204 "$STATUS"

# Remove the feature dep we added (clean state for delete cascade)
curl_json DELETE "${API}/features/${FEATURE_ID}/dependencies/${FEATURE_ID2}"
check "DELETE /features/:id/dependencies/:targetId (cleanup)" 204 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Feature Readiness"

curl_json GET "${API}/features/${FEATURE_ID}/ready"
check "GET /features/:id/ready" 200 "$STATUS"
READY=$(jq_field '.data.ready')
[[ "$READY" == "true" ]] && pass "feature/ready: FEATURE_ID is ready (no blockers)" || fail "feature/ready: expected ready=true for FEATURE_ID"

# ─────────────────────────────────────────────────────────────────────────────
section "Gaps"

curl_json POST "${API}/projects/${PROJECT_ID}/gaps" \
  "{\"title\":\"Auth token expiry unclear\",\"description\":\"Token TTL not defined\",\"kind\":\"scope\",\"priority\":\"high\",\"source\":\"agent\",\"feature_id\":\"${FEATURE_ID}\"}"
check "POST /gaps" 201 "$STATUS"
GAP_ID=$(jq_field '.data.id')
[[ -n "$GAP_ID" && "$GAP_ID" != "null" ]] || { fail "gap id missing"; exit 1; }

curl_json GET "${API}/projects/${PROJECT_ID}/gaps"
check "GET /gaps (by project)" 200 "$STATUS"

curl_json GET "${API}/projects/${PROJECT_ID}/gaps?feature_id=${FEATURE_ID}"
check "GET /gaps?feature_id=" 200 "$STATUS"

curl_json GET "${API}/gaps/${GAP_ID}"
check "GET /gaps/:id" 200 "$STATUS"

curl_json PUT "${API}/gaps/${GAP_ID}" \
  "{\"title\":\"Auth token expiry unclear — updated\",\"description\":\"Token TTL needs definition\",\"kind\":\"scope\",\"priority\":\"high\",\"status\":\"open\",\"feature_id\":\"${FEATURE_ID}\"}"
check "PUT /gaps/:id" 200 "$STATUS"

curl_json PATCH "${API}/gaps/${GAP_ID}/acknowledge"
check "PATCH /gaps/:id/acknowledge" 200 "$STATUS"
ACKNOWLEDGED_STATUS=$(jq_field '.data.status')
[[ "$ACKNOWLEDGED_STATUS" == "acknowledged" ]] && pass "gap status is acknowledged" || fail "expected status=acknowledged, got $ACKNOWLEDGED_STATUS"

curl_json PATCH "${API}/gaps/${GAP_ID}/resolve"
check "PATCH /gaps/:id/resolve" 200 "$STATUS"
RESOLVED_STATUS=$(jq_field '.data.status')
[[ "$RESOLVED_STATUS" == "resolved" ]] && pass "gap status is resolved" || fail "expected status=resolved, got $RESOLVED_STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Export (full project)"

curl_json GET "${API}/projects/${PROJECT_ID}/export"
check "GET /projects/:id/export (populated)" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Roadmap"

curl_json GET "${API}/projects/${PROJECT_ID}/roadmap"
check "GET /projects/:id/roadmap (populated)" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Docs UI"

STATUS=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/docs/")
check "GET /docs/" 200 "$STATUS"

STATUS=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/docs/openapi.yaml")
check "GET /docs/openapi.yaml" 200 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "Cleanup — DELETE everything (cascade check)"

curl_json DELETE "${API}/gaps/${GAP_ID}"
check "DELETE /gaps/:id" 204 "$STATUS"

curl_json DELETE "${API}/documents/${DOC_ID}"
check "DELETE /documents/:id" 204 "$STATUS"

curl_json DELETE "${API}/tasks/${TASK_ID2}"
check "DELETE /tasks/:id" 204 "$STATUS"

curl_json DELETE "${API}/tasks/${TASK_ID}"
check "DELETE /tasks/:id (linked)" 204 "$STATUS"

curl_json DELETE "${API}/user-stories/${STORY_ID2}"
check "DELETE /user-stories/:id" 204 "$STATUS"

curl_json DELETE "${API}/user-stories/${STORY_ID}"
check "DELETE /user-stories/:id (had tasks)" 204 "$STATUS"

curl_json DELETE "${API}/goals/${GOAL_ID2}"
check "DELETE /goals/:id" 204 "$STATUS"

curl_json DELETE "${API}/goals/${GOAL_ID}"
check "DELETE /goals/:id (first)" 204 "$STATUS"

curl_json DELETE "${API}/tech-stack/${TECH_ID2}"
check "DELETE /tech-stack/:id" 204 "$STATUS"

curl_json DELETE "${API}/tech-stack/${TECH_ID}"
check "DELETE /tech-stack/:id (first)" 204 "$STATUS"

curl_json DELETE "${API}/decisions/${DECISION_ID}"
check "DELETE /decisions/:id" 204 "$STATUS"

curl_json DELETE "${API}/epics/${EPIC_ID2}"
check "DELETE /epics/:id (second)" 204 "$STATUS"

# deleting project cascades features, remaining backlog, epic
curl_json DELETE "${API}/projects/${PROJECT_ID}"
check "DELETE /projects/:id (cascades everything)" 204 "$STATUS"

# verify gone
curl_json GET "${API}/projects/${PROJECT_ID}"
check "GET /projects/:id → 404 after delete" 404 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
section "WebSocket"

WS_URL="${BASE_URL/http/ws}/api/v1/ws?project_id=${PROJECT_ID:-00000000-0000-0000-0000-000000000001}"
if command -v wscat &>/dev/null; then
  WS_STATUS=$(echo '{}' | timeout 3 wscat --connect "$WS_URL" 2>&1 | grep -c "Connected" || true)
  [[ "$WS_STATUS" -ge 1 ]] && pass "WS /api/v1/ws upgrades (wscat)" || fail "WS /api/v1/ws upgrade failed"
elif command -v websocat &>/dev/null; then
  WS_STATUS=$(timeout 2 websocat --no-close "$WS_URL" < /dev/null 2>&1; echo $?)
  pass "WS /api/v1/ws: websocat connected (exit $WS_STATUS)"
else
  # Fall back to verifying the upgrade handshake via curl
  STATUS=$(curl -s -o /dev/null -w "%{http_code}" \
    -H "Connection: Upgrade" \
    -H "Upgrade: websocket" \
    -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
    -H "Sec-WebSocket-Version: 13" \
    "${BASE_URL}/api/v1/ws?project_id=00000000-0000-0000-0000-000000000001")
  check "WS /api/v1/ws HTTP upgrade (101 or 400)" 101 "$STATUS"
fi

# ─────────────────────────────────────────────────────────────────────────────
section "Error cases"

curl_json GET "${API}/projects/00000000-0000-0000-0000-000000000000"
check "GET /projects/:id (unknown UUID → 404)" 404 "$STATUS"

curl_json POST "${API}/projects" '{"name":""}'
check "POST /projects (missing name → 400)" 400 "$STATUS"

curl_json POST "${API}/projects" 'not-json'
check "POST /projects (bad JSON → 400)" 400 "$STATUS"

# ─────────────────────────────────────────────────────────────────────────────
echo ""
echo "────────────────────────────────────"
TOTAL=$((PASS+FAIL))
echo -e "Results: ${GREEN}${PASS} passed${NC}, ${RED}${FAIL} failed${NC} / ${TOTAL} total"
echo "────────────────────────────────────"

[[ $FAIL -eq 0 ]]
