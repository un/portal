#!/usr/bin/env bash

set -euo pipefail

if [[ "${LIVE_BACKEND_E2E:-0}" != "1" ]]; then
  echo "SKIP (live env not configured): set LIVE_BACKEND_E2E=1"
  exit 0
fi

if [[ -z "${LIVE_CONTROL_BACKEND_ENDPOINT:-}" || -z "${LIVE_CONTROL_BACKEND_TOKEN:-}" ]]; then
  echo "SKIP (live env not configured): LIVE_CONTROL_BACKEND_ENDPOINT and LIVE_CONTROL_BACKEND_TOKEN are required"
  exit 0
fi

export CONTROL_BACKEND_MODE="live"
export CONTROL_BACKEND_ENDPOINT="${LIVE_CONTROL_BACKEND_ENDPOINT}"
export CONTROL_BACKEND_TOKEN="${LIVE_CONTROL_BACKEND_TOKEN}"

go test ./apps/agent-cli/cmd -run 'TestCLIIntegrationLiveModeEnvGated' -count=1 -v
