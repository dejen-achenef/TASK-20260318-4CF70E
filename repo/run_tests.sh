#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

echo "========================================"
echo " Pharmaceutical Platform Test Runner"
echo "========================================"
echo ""

start_ts="$(date +%s)"

unit_status=0
api_status=0

echo "[1/2] Running unit tests..."
if ./unit_tests/run_unit_tests.sh; then
  unit_status=0
else
  unit_status=1
fi
echo ""

echo "[2/2] Running API functional tests..."
if ./API_tests/run_api_tests.sh; then
  api_status=0
else
  api_status=1
fi
echo ""

end_ts="$(date +%s)"
elapsed="$((end_ts-start_ts))"

echo "========================================"
echo " Final Test Summary"
echo "========================================"
echo "Unit tests: $([[ $unit_status -eq 0 ]] && echo PASS || echo FAIL)"
echo "API tests:  $([[ $api_status -eq 0 ]] && echo PASS || echo FAIL)"
echo "Elapsed:    ${elapsed}s"
echo "========================================"

if [[ $unit_status -ne 0 || $api_status -ne 0 ]]; then
  exit 1
fi
