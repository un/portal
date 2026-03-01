#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

relay_base="${RELAY_READY_URL:-}"
if [[ -z "${relay_base}" ]]; then
  echo "SKIP (relay probe not configured): set RELAY_READY_URL"
else
  relay_base="${relay_base%/}"
  echo "relay liveness: ${relay_base}/livez"
  curl -fsS "${relay_base}/livez" >/dev/null
  echo "relay readiness: ${relay_base}/readyz"
  curl -fsS "${relay_base}/readyz" >/dev/null
fi

if [[ "${RUNTIME_PROBE_ENABLED:-0}" != "1" ]]; then
  echo "SKIP (runtime probe not configured): set RUNTIME_PROBE_ENABLED=1"
  exit 0
fi

echo "runtime liveness probe"
(
  cd "${ROOT_DIR}"
  go run ./apps/agent-cli probe --type liveness
)

echo "runtime readiness probe"
(
  cd "${ROOT_DIR}"
  go run ./apps/agent-cli probe --type readiness
)
