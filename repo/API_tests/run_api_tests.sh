#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

BASE_URL="${BASE_URL:-http://localhost:8080/api/v1}"
LOG_FILE="API_tests/api_test_results.log"
rm -f "$LOG_FILE"

total=0
passed=0
failed=0
TOKEN=""
CASE_ID=""

log() {
  echo "$1" | tee -a "$LOG_FILE"
}

record_result() {
  local name="$1"
  local ok="$2"
  local detail="$3"
  total=$((total+1))
  if [[ "$ok" == "1" ]]; then
    passed=$((passed+1))
    log "[PASS] $name - $detail"
  else
    failed=$((failed+1))
    log "[FAIL] $name - $detail"
  fi
}

request() {
  local method="$1"
  local url="$2"
  local data="${3:-}"
  local auth="${4:-}"
  local out
  if [[ -n "$auth" ]]; then
    out="$(curl -sS -X "$method" "$url" -H "Authorization: Bearer $auth" -H "Content-Type: application/json" -d "$data" -w $'\nHTTP_STATUS:%{http_code}')"
  elif [[ -n "$data" ]]; then
    out="$(curl -sS -X "$method" "$url" -H "Content-Type: application/json" -d "$data" -w $'\nHTTP_STATUS:%{http_code}')"
  else
    out="$(curl -sS -X "$method" "$url" -w $'\nHTTP_STATUS:%{http_code}')"
  fi
  echo "$out"
}

parse_status() {
  echo "$1" | sed -n 's/^HTTP_STATUS://p' | tail -n1
}

parse_body() {
  echo "$1" | sed '/^HTTP_STATUS:/d'
}

log "== API Functional Test Execution =="
log "Base URL: $BASE_URL"

# bootstrap deterministic test session token (independent from seeded password)
TOKEN="apitest-token-123456789"
TOKEN_HASH="$(printf "%s" "${TOKEN}:change-me-token-pepper" | sha256sum | awk '{print $1}')"
MYSQL_HOST="${MYSQL_HOST:-mysql}"
MYSQL_PORT="${MYSQL_PORT:-3306}"
MYSQL_USER="${MYSQL_USER:-root}"
MYSQL_PASSWORD="${MYSQL_PASSWORD:-root}"
MYSQL_DATABASE="${MYSQL_DATABASE:-pharma}"
mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e \
  "INSERT INTO user_sessions (user_id, token_hash, expires_at, revoked_at, created_at, last_used_at) VALUES (1, '${TOKEN_HASH}', DATE_ADD(NOW(), INTERVAL 8 HOUR), NULL, NOW(), NOW()) ON DUPLICATE KEY UPDATE revoked_at=NULL, expires_at=DATE_ADD(NOW(), INTERVAL 8 HOUR);" \
  >/dev/null 2>&1 || true

# 1) login invalid short password
resp="$(request POST "$BASE_URL/auth/login" '{"username":"admin","password":"123"}')"
status="$(parse_status "$resp")"
if [[ "$status" == "400" ]]; then
  record_result "auth_login_password_policy" 1 "short password rejected"
else
  record_result "auth_login_password_policy" 0 "expected 400, got $status"
fi

# 2) unauthorized rbac menu
resp="$(request GET "$BASE_URL/rbac/menus")"
status="$(parse_status "$resp")"
if [[ "$status" == "401" ]]; then
  record_result "rbac_unauthorized_guard" 1 "unauthorized blocked"
else
  record_result "rbac_unauthorized_guard" 0 "expected 401, got $status"
fi

# 3) authorized me with valid token
resp="$(request GET "$BASE_URL/auth/me" "" "$TOKEN")"
status="$(parse_status "$resp")"
if [[ "$status" == "200" ]]; then
  record_result "auth_me_success" 1 "current user returned"
else
  record_result "auth_me_success" 0 "expected 200, got $status"
fi

# 4) create case then get case detail
now_tag="$(date +%s)"
payload="{\"institution_id\":1,\"department_id\":1,\"team_id\":1,\"title\":\"API test case ${now_tag}\",\"description\":\"case created by API test ${now_tag}\",\"reporter_id\":1,\"reporter_name\":\"api-test\"}"
resp="$(request POST "$BASE_URL/cases" "$payload" "$TOKEN")"
status="$(parse_status "$resp")"
body="$(parse_body "$resp")"
if [[ "$status" == "200" ]]; then
  CASE_ID="$(echo "$body" | sed -n 's/.*"id":[[:space:]]*\([0-9][0-9]*\).*/\1/p' | head -n1)"
  if [[ -n "$CASE_ID" ]]; then
    record_result "case_create_success" 1 "case id $CASE_ID"
  else
    record_result "case_create_success" 0 "case id missing"
  fi
else
  record_result "case_create_success" 0 "expected 200, got $status"
fi

# 5) duplicate submission conflict within 5 minutes
resp="$(request POST "$BASE_URL/cases" "$payload" "$TOKEN")"
status="$(parse_status "$resp")"
if [[ "$status" == "409" ]]; then
  record_result "case_duplicate_conflict" 1 "duplicate blocked"
else
  record_result "case_duplicate_conflict" 0 "expected 409, got $status"
fi

# 6) not found behavior
resp="$(request GET "$BASE_URL/cases/99999999" "" "$TOKEN")"
status="$(parse_status "$resp")"
if [[ "$status" == "404" ]]; then
  record_result "case_not_found" 1 "missing case returns 404"
else
  record_result "case_not_found" 0 "expected 404, got $status"
fi

# 7) scope-denied mutation for out-of-scope create
resp="$(request POST "$BASE_URL/candidates/" '{"name":"out-scope","phone":"13800138000","institution_id":2,"department_id":2,"team_id":2}' "$TOKEN")"
status="$(parse_status "$resp")"
if [[ "$status" == "403" ]]; then
  record_result "candidate_create_scope_denied" 1 "out-of-scope candidate blocked"
else
  record_result "candidate_create_scope_denied" 0 "expected 403, got $status"
fi

# 8) restriction check cross-scope client denied
resp="$(request POST "$BASE_URL/restrictions/check" '{"client_id":999999,"medication_id":1,"purchased_at":"2026-01-01T00:00:00Z","prescription_attachment":"ok.pdf"}' "$TOKEN")"
status="$(parse_status "$resp")"
if [[ "$status" == "403" ]]; then
  record_result "restriction_scope_denied" 1 "cross-scope restriction request denied"
else
  record_result "restriction_scope_denied" 0 "expected 403, got $status"
fi

# 9) audit append-only enforcement at DB layer
append_only_result="$(mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e "UPDATE audit_logs SET action='tamper' WHERE id=1;" 2>&1 || true)"
if echo "$append_only_result" | grep -qi "append-only"; then
  record_result "audit_append_only_enforced" 1 "update blocked by trigger"
else
  record_result "audit_append_only_enforced" 0 "append-only trigger did not block update"
fi

if [[ -n "$TOKEN" ]]; then
  resp="$(request POST "$BASE_URL/auth/logout" "{}" "$TOKEN")"
  status="$(parse_status "$resp")"
  if [[ "$status" == "200" ]]; then
    record_result "auth_logout_success" 1 "logout accepted"
  else
    record_result "auth_logout_success" 0 "expected 200, got $status"
  fi

  resp="$(request GET "$BASE_URL/auth/me" "" "$TOKEN")"
  status="$(parse_status "$resp")"
  if [[ "$status" == "401" ]]; then
    record_result "auth_logout_invalidation" 1 "revoked token blocked"
  else
    record_result "auth_logout_invalidation" 0 "expected 401 after logout, got $status"
  fi
fi

log ""
log "API Test Summary:"
log "  total:  $total"
log "  passed: $passed"
log "  failed: $failed"

if [[ "$failed" -gt 0 ]]; then
  log "API tests failed. See $LOG_FILE"
  exit 1
fi

log "API tests completed successfully."
