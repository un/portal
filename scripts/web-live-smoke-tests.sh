#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

if [[ "${LIVE_BACKEND_E2E:-0}" != "1" ]]; then
  echo "SKIP (live env not configured): LIVE_BACKEND_E2E is not set to 1"
  exit 0
fi

if [[ -z "${LIVE_CONTROL_BACKEND_ENDPOINT:-}" ]]; then
  echo "SKIP (live env not configured): LIVE_CONTROL_BACKEND_ENDPOINT is required"
  exit 0
fi

if [[ -z "${LIVE_WEB_ACCESS_TOKEN:-}" && -z "${LIVE_CONTROL_BACKEND_TOKEN:-}" ]]; then
  echo "SKIP (live env not configured): LIVE_WEB_ACCESS_TOKEN or LIVE_CONTROL_BACKEND_TOKEN is required"
  exit 0
fi

echo "Running web live smoke contract test"
(cd "$ROOT_DIR" && bash "$ROOT_DIR/scripts/pnpmw.sh" --filter @portal/web test -- src/lib/web-live-contract-smoke.test.ts)
