#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

if [[ "${AUTH_ROLLBACK_ENABLED:-0}" != "1" ]]; then
  echo "SKIP (auth rollback check not enabled): set AUTH_ROLLBACK_ENABLED=1"
  exit 0
fi

required_vars=(AUTH_ISSUER_URL AUTH_CLIENT_ID AUTH_CLIENT_SECRET CONTROL_BACKEND_ENDPOINT)
for key in "${required_vars[@]}"; do
  if [[ -z "${!key:-}" ]]; then
    echo "FAIL: ${key} is required when AUTH_ROLLBACK_ENABLED=1"
    exit 1
  fi
done

echo "auth rollback preflight: env contract satisfied"

(
  cd "${ROOT_DIR}"
  go run ./apps/agent-cli probe --type liveness
)

if [[ -n "${RELAY_READY_URL:-}" ]]; then
  echo "relay rollback readiness check"
  curl -fsS "${RELAY_READY_URL%/}/readyz" >/dev/null
else
  echo "SKIP (relay rollback check): RELAY_READY_URL not set"
fi

echo "auth rollback preflight complete"
