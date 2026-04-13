#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

echo "== Unit Test Execution =="
echo "Scope: core logic, boundary checks, and error-path behavior"

LOG_FILE="unit_tests/unit_test_results.log"
rm -f "$LOG_FILE"

if command -v go >/dev/null 2>&1; then
  go test ./src/backend/internal/security ./src/backend/internal/caseflow ./src/backend/internal/auth ./src/backend/internal/candidate ./src/backend/internal/compliance ./src/backend/internal/rbac ./src/backend/internal/match ./src/backend/internal/fileplatform ./src/backend/internal/fee -v | tee "$LOG_FILE"
else
  echo "go binary not found locally, running tests in container..." | tee -a "$LOG_FILE"
  MOUNT_PATH="$ROOT_DIR"
  if pwd -W >/dev/null 2>&1; then
    MOUNT_PATH="$(cd "$ROOT_DIR" && pwd -W)"
  fi
  MSYS_NO_PATHCONV=1 docker run --rm \
    -v "${MOUNT_PATH}:/app" \
    -w /app \
    golang:1.23-alpine \
    go test ./src/backend/internal/security ./src/backend/internal/caseflow ./src/backend/internal/auth ./src/backend/internal/candidate ./src/backend/internal/compliance ./src/backend/internal/rbac ./src/backend/internal/match ./src/backend/internal/fileplatform ./src/backend/internal/fee -v | tee -a "$LOG_FILE"
fi

TOTAL=$(grep -c "^=== RUN" "$LOG_FILE" || true)
FAILED=$(grep -c "^--- FAIL" "$LOG_FILE" || true)
PASSED=$((TOTAL-FAILED))

echo ""
echo "Unit Test Summary:"
echo "  total:  $TOTAL"
echo "  passed: $PASSED"
echo "  failed: $FAILED"

if [[ "$FAILED" -gt 0 ]]; then
  echo "Unit tests failed. See $LOG_FILE"
  exit 1
fi

echo "Unit tests completed successfully."
