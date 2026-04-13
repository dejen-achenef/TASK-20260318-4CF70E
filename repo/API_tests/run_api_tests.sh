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
TOKEN_2=""
CASE_ID=""

log() {
  echo "$1" | tee -a "$LOG_FILE"
}

fail_setup() {
  log "[FAIL] setup - $1"
  exit 1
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
  >/dev/null || fail_setup "failed to seed primary API test session"
TOKEN_2="apitest-token-987654321"
TOKEN_HASH_2="$(printf "%s" "${TOKEN_2}:change-me-token-pepper" | sha256sum | awk '{print $1}')"
mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e \
  "INSERT IGNORE INTO users(username, password_hash, created_at) VALUES ('apitest2', '\$2a\$10\$n9QxWwNQ8gqqI8J2H8iR3eaJQ5G8sWm2N5hLCu0L4u0Dq6mR1mM7e', NOW());" \
  >/dev/null || fail_setup "failed to seed secondary API test user"
USER2_ID="$(mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -Nse "SELECT id FROM users WHERE username='apitest2' LIMIT 1;" || true)"
if [[ -n "$USER2_ID" ]]; then
  mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e \
    "INSERT IGNORE INTO user_roles(user_id, role_id) SELECT ${USER2_ID}, role_id FROM user_roles WHERE user_id=1;" \
    >/dev/null || fail_setup "failed to seed secondary user roles"
  mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e \
    "INSERT IGNORE INTO user_scopes(user_id, scope_id) SELECT ${USER2_ID}, scope_id FROM user_scopes WHERE user_id=1;" \
    >/dev/null || fail_setup "failed to seed secondary user scopes"
fi
ACTOR2_ID="${USER2_ID:-1}"
mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e \
  "INSERT INTO user_sessions (user_id, token_hash, expires_at, revoked_at, created_at, last_used_at) VALUES (${ACTOR2_ID}, '${TOKEN_HASH_2}', DATE_ADD(NOW(), INTERVAL 8 HOUR), NULL, NOW(), NOW()) ON DUPLICATE KEY UPDATE revoked_at=NULL, expires_at=DATE_ADD(NOW(), INTERVAL 8 HOUR);" \
  >/dev/null || fail_setup "failed to seed secondary API test session"

# Fixture: user without rbac:manage (for RBAC mutation negative tests)
mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e "
INSERT INTO roles (id, name, description) VALUES (50, 'apitest_no_rbac_manage', 'API test limited')
  ON DUPLICATE KEY UPDATE name=VALUES(name), description=VALUES(description);
DELETE FROM role_permissions WHERE role_id=50;
INSERT INTO role_permissions (role_id, permission_id) SELECT 50, id FROM permissions WHERE code='dashboard:view';
INSERT INTO users (id, username, password_hash, created_at)
VALUES (88, 'apitest_no_rbac_88', '\$2a\$10\$n9QxWwNQ8gqqI8J2H8iR3eaJQ5G8sWm2N5hLCu0L4u0Dq6mR1mM7e', NOW())
  ON DUPLICATE KEY UPDATE username=VALUES(username), password_hash=VALUES(password_hash);
DELETE FROM user_roles WHERE user_id=88;
INSERT INTO user_roles (user_id, role_id) VALUES (88, 50);
DELETE FROM user_scopes WHERE user_id=88;
INSERT IGNORE INTO user_scopes (user_id, scope_id) SELECT 88, scope_id FROM user_scopes WHERE user_id=1;
" >/dev/null || fail_setup "failed to seed RBAC negative-test user fixture"
TOKEN_NO_RBAC="apitest-token-no-rbac-manage"
TOKEN_HASH_NR="$(printf "%s" "${TOKEN_NO_RBAC}:change-me-token-pepper" | sha256sum | awk '{print $1}')"
mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e \
  "INSERT INTO user_sessions (user_id, token_hash, expires_at, revoked_at, created_at, last_used_at) VALUES (88, '${TOKEN_HASH_NR}', DATE_ADD(NOW(), INTERVAL 8 HOUR), NULL, NOW(), NOW()) ON DUPLICATE KEY UPDATE revoked_at=NULL, expires_at=DATE_ADD(NOW(), INTERVAL 8 HOUR);" \
  >/dev/null || fail_setup "failed to seed RBAC negative-test session"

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

# 5b) cross-actor(token) duplicate still blocked within 5 minutes
resp="$(request POST "$BASE_URL/cases" "$payload" "$TOKEN_2")"
status="$(parse_status "$resp")"
if [[ "$status" == "409" ]]; then
  record_result "case_duplicate_cross_actor_blocked" 1 "cross-token duplicate blocked"
else
  record_result "case_duplicate_cross_actor_blocked" 0 "expected 409, got $status"
fi

# 6) not found behavior
resp="$(request GET "$BASE_URL/cases/99999999" "" "$TOKEN")"
status="$(parse_status "$resp")"
if [[ "$status" == "404" ]]; then
  record_result "case_not_found" 1 "missing case returns 404"
else
  record_result "case_not_found" 0 "expected 404, got $status"
fi

# 6b) strict rolling-window duplicate boundary (4m59s blocked, 5m01s allowed)
boundary_tag="$(date +%s)"
boundary_title="api boundary case ${boundary_tag}"
boundary_desc="rolling duplicate payload ${boundary_tag}"
boundary_reporter="api-boundary"
boundary_payload="{\"institution_id\":1,\"department_id\":1,\"team_id\":1,\"title\":\"${boundary_title}\",\"description\":\"${boundary_desc}\",\"reporter_id\":1,\"reporter_name\":\"${boundary_reporter}\"}"
boundary_resp="$(request POST "$BASE_URL/cases" "$boundary_payload" "$TOKEN")"
boundary_status="$(parse_status "$boundary_resp")"
boundary_body="$(parse_body "$boundary_resp")"
BOUNDARY_CASE_ID=""
if [[ "$boundary_status" == "200" ]]; then
  BOUNDARY_CASE_ID="$(echo "$boundary_body" | sed -n 's/.*"id":[[:space:]]*\([0-9][0-9]*\).*/\1/p' | head -n1)"
fi
if [[ -z "$BOUNDARY_CASE_ID" ]]; then
  record_result "case_duplicate_rolling_window_boundary" 0 "failed to create boundary anchor case"
else
  fp_payload="1|1|1|${boundary_title}|${boundary_desc}|1|${boundary_reporter}"
  fp_hash="$(printf "%s" "$fp_payload" | sha256sum | awk '{print $1}')"
  mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e \
    "UPDATE case_request_fingerprints SET case_pk=${BOUNDARY_CASE_ID}, last_seen_at=DATE_SUB(UTC_TIMESTAMP(), INTERVAL 4 MINUTE 59 SECOND) WHERE fingerprint='${fp_hash}';" \
    >/dev/null || fail_setup "failed to prime 4m59s rolling-window boundary fixture"
  blocked_resp="$(request POST "$BASE_URL/cases" "$boundary_payload" "$TOKEN_2")"
  blocked_status="$(parse_status "$blocked_resp")"
  mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e \
    "UPDATE case_request_fingerprints SET case_pk=${BOUNDARY_CASE_ID}, last_seen_at=DATE_SUB(UTC_TIMESTAMP(), INTERVAL 5 MINUTE 1 SECOND) WHERE fingerprint='${fp_hash}';" \
    >/dev/null || fail_setup "failed to prime 5m01s rolling-window boundary fixture"
  allowed_resp="$(request POST "$BASE_URL/cases" "$boundary_payload" "$TOKEN_2")"
  allowed_status="$(parse_status "$allowed_resp")"
  if [[ "$blocked_status" == "409" && "$allowed_status" == "200" ]]; then
    record_result "case_duplicate_rolling_window_boundary" 1 "4m59s blocked; 5m01s allowed"
  else
    record_result "case_duplicate_rolling_window_boundary" 0 "expected 409 then 200, got ${blocked_status} then ${allowed_status}"
  fi
fi

# 7) case record attachment linkage must be governed
if [[ -n "$CASE_ID" ]]; then
  resp="$(request POST "$BASE_URL/cases/$CASE_ID/records" '{"record_type":"processing","note":"invalid link","attachment_file_id":999999}' "$TOKEN")"
  status="$(parse_status "$resp")"
  if [[ "$status" == "403" || "$status" == "400" ]]; then
    record_result "case_attachment_linkage_enforced" 1 "invalid file linkage rejected"
  else
    record_result "case_attachment_linkage_enforced" 0 "expected 403/400, got $status"
  fi
fi

# 7b) valid governed case attachment should succeed
if [[ -n "$CASE_ID" ]]; then
  FILE_SHA="$(printf "case-attachment-%s" "$CASE_ID" | sha256sum | awk '{print $1}')"
  INSERTED_FILE_ID="$(mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -Nse "INSERT INTO file_objects(file_name, ext, size_bytes, sha256, storage_path, created_by, created_at) VALUES ('api-case-attach.txt','.txt',16,'${FILE_SHA}','/tmp/api-case-attach.txt',1,NOW()); SELECT LAST_INSERT_ID();" 2>/dev/null || true)"
  if [[ -n "$INSERTED_FILE_ID" ]]; then
    mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e "INSERT INTO file_references(file_id, module_name, entity_type, entity_id, field_name, created_at) VALUES (${INSERTED_FILE_ID}, 'caseflow', 'case', ${CASE_ID}, 'record_attachment', NOW());" >/dev/null || fail_setup "failed to seed governed case attachment reference"
    resp="$(request POST "$BASE_URL/cases/$CASE_ID/records" "{\"record_type\":\"processing\",\"note\":\"valid link\",\"attachment_file_id\":${INSERTED_FILE_ID}}" "$TOKEN")"
    status="$(parse_status "$resp")"
    if [[ "$status" == "200" ]]; then
      record_result "case_attachment_linkage_positive" 1 "valid governed linkage accepted"
    else
      record_result "case_attachment_linkage_positive" 0 "expected 200, got $status"
    fi
  else
    record_result "case_attachment_linkage_positive" 0 "failed to provision governed file fixture"
  fi
fi

# 7c) ownership mismatch on governed attachment should be denied
if [[ -n "$CASE_ID" ]]; then
  FILE_SHA_MISMATCH="$(printf "case-attachment-mismatch-%s" "$CASE_ID" | sha256sum | awk '{print $1}')"
  MISMATCH_FILE_ID="$(mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -Nse "INSERT INTO file_objects(file_name, ext, size_bytes, sha256, storage_path, created_by, created_at) VALUES ('api-case-mismatch.txt','.txt',18,'${FILE_SHA_MISMATCH}','/tmp/api-case-mismatch.txt',${ACTOR2_ID},NOW()); SELECT LAST_INSERT_ID();" || true)"
  if [[ -n "$MISMATCH_FILE_ID" ]]; then
    mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -e "INSERT INTO file_references(file_id, module_name, entity_type, entity_id, field_name, created_at) VALUES (${MISMATCH_FILE_ID}, 'caseflow', 'case', ${CASE_ID}, 'record_attachment', NOW());" >/dev/null || fail_setup "failed to seed ownership mismatch fixture"
    resp="$(request POST "$BASE_URL/cases/$CASE_ID/records" "{\"record_type\":\"processing\",\"note\":\"ownership mismatch\",\"attachment_file_id\":${MISMATCH_FILE_ID}}" "$TOKEN")"
    status="$(parse_status "$resp")"
    if [[ "$status" == "403" ]]; then
      record_result "case_attachment_ownership_mismatch_denied" 1 "cross-owner governed attachment blocked"
    else
      record_result "case_attachment_ownership_mismatch_denied" 0 "expected 403, got $status"
    fi
  else
    record_result "case_attachment_ownership_mismatch_denied" 0 "failed to provision ownership mismatch fixture"
  fi
fi

# 8) scope-denied mutation for out-of-scope create
resp="$(request POST "$BASE_URL/candidates/" '{"name":"out-scope","phone":"13800138000","institution_id":2,"department_id":2,"team_id":2}' "$TOKEN")"
status="$(parse_status "$resp")"
if [[ "$status" == "403" ]]; then
  record_result "candidate_create_scope_denied" 1 "out-of-scope candidate blocked"
else
  record_result "candidate_create_scope_denied" 0 "expected 403, got $status"
fi

# 9) restriction check cross-scope client denied
resp="$(request POST "$BASE_URL/restrictions/check" '{"client_id":999999,"medication_id":1,"purchased_at":"2026-01-01T00:00:00Z","prescription_attachment":"ok.pdf"}' "$TOKEN")"
status="$(parse_status "$resp")"
if [[ "$status" == "403" ]]; then
  record_result "restriction_scope_denied" 1 "cross-scope restriction request denied"
else
  record_result "restriction_scope_denied" 0 "expected 403, got $status"
fi

# 9a) fee update mixed-scope payload must be denied
fee_payload='{"institution_id":1,"department_id":1,"team_id":1,"fee_type":"service","amount":10.5,"currency":"CNY","note":"api fee seed"}'
resp="$(request POST "$BASE_URL/fees" "$fee_payload" "$TOKEN")"
status="$(parse_status "$resp")"
fee_body="$(parse_body "$resp")"
FEE_ID=""
if [[ "$status" == "200" ]]; then
  FEE_ID="$(echo "$fee_body" | sed -n 's/.*"id":[[:space:]]*\([0-9][0-9]*\).*/\1/p' | head -n1)"
fi
if [[ -n "$FEE_ID" ]]; then
  resp="$(request PUT "$BASE_URL/fees/${FEE_ID}" '{"institution_id":2,"department_id":2,"team_id":2,"fee_type":"service","amount":20.5,"currency":"CNY","note":"out-of-scope update"}' "$TOKEN")"
  status="$(parse_status "$resp")"
  if [[ "$status" == "403" ]]; then
    record_result "fee_update_mixed_scope_denied" 1 "mixed-scope update rejected"
  else
    record_result "fee_update_mixed_scope_denied" 0 "expected 403, got $status"
  fi
else
  record_result "fee_update_mixed_scope_denied" 0 "failed to provision in-scope fee fixture"
fi

# 9b) unknown medication id must be rejected with no purchase side effects
before_unknown_med_count="$(mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -Nse "SELECT COUNT(1) FROM medication_purchase_history WHERE client_id=1 AND medication_id=999999;" || true)"
resp="$(request POST "$BASE_URL/restrictions/check" '{"client_id":1,"medication_id":999999,"purchased_at":"2026-01-01T00:00:00Z","prescription_attachment":"ok.pdf"}' "$TOKEN")"
status="$(parse_status "$resp")"
after_unknown_med_count="$(mysql -h "$MYSQL_HOST" -P "$MYSQL_PORT" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" -Nse "SELECT COUNT(1) FROM medication_purchase_history WHERE client_id=1 AND medication_id=999999;" || true)"
if [[ "$status" == "400" && "$before_unknown_med_count" == "$after_unknown_med_count" ]]; then
  record_result "restriction_unknown_medication_rejected" 1 "unknown medication blocked and purchase history unchanged"
else
  record_result "restriction_unknown_medication_rejected" 0 "expected 400 + unchanged purchase count, got status=$status before=$before_unknown_med_count after=$after_unknown_med_count"
fi

# 9c) RBAC role mutation — authorized (rbac:manage)
resp="$(request POST "$BASE_URL/rbac/users/${ACTOR2_ID}/roles" '{"role_ids":[1]}' "$TOKEN")"
status="$(parse_status "$resp")"
body="$(parse_body "$resp")"
if [[ "$status" == "200" ]] && echo "$body" | grep -qi "updated"; then
  record_result "rbac_update_roles_authorized" 1 "admin token updated roles"
else
  record_result "rbac_update_roles_authorized" 0 "expected 200 with updated true, got $status body=$body"
fi

# 9d) RBAC role mutation — forbidden without rbac:manage
resp="$(request POST "$BASE_URL/rbac/users/1/roles" '{"role_ids":[1]}' "$TOKEN_NO_RBAC")"
status="$(parse_status "$resp")"
body="$(parse_body "$resp")"
if [[ "$status" == "403" ]] && echo "$body" | grep -q "AUTH_ROLE_DENIED"; then
  record_result "rbac_update_roles_forbidden" 1 "limited token denied"
else
  record_result "rbac_update_roles_forbidden" 0 "expected 403 AUTH_ROLE_DENIED, got $status body=$body"
fi

# 9e) RBAC role mutation — unauthorized without bearer
resp="$(request POST "$BASE_URL/rbac/users/1/roles" '{"role_ids":[1]}' "")"
status="$(parse_status "$resp")"
if [[ "$status" == "401" ]]; then
  record_result "rbac_update_roles_unauthorized" 1 "missing bearer rejected"
else
  record_result "rbac_update_roles_unauthorized" 0 "expected 401, got $status"
fi

# 9f) RBAC role mutation — invalid token
resp="$(request POST "$BASE_URL/rbac/users/1/roles" '{"role_ids":[1]}' "not-a-valid-session-token")"
status="$(parse_status "$resp")"
if [[ "$status" == "401" ]]; then
  record_result "rbac_update_roles_invalid_token" 1 "invalid token rejected"
else
  record_result "rbac_update_roles_invalid_token" 0 "expected 401, got $status"
fi

# 9g) fees list authorized
resp="$(request GET "$BASE_URL/fees" "" "$TOKEN")"
status="$(parse_status "$resp")"
if [[ "$status" == "200" ]]; then
  record_result "fees_list_authorized" 1 "fees list ok"
else
  record_result "fees_list_authorized" 0 "expected 200, got $status"
fi

# 10) audit append-only enforcement at DB layer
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
