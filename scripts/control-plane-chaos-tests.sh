#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

echo "Running runtime outage/failure-injection checks"
go test ./apps/agent-cli/internal/runtime -run 'TestClientRuntimeFailsWhenControlPlaneUnavailable|TestClientRuntimeReconnectsSubscriptionAfterDrop' -count=1

echo "Running relay readiness degradation checks"
go test ./apps/relay/internal/relay -run 'TestServiceReadyzReportsBackendOutage' -count=1

if [[ ! -d "$ROOT_DIR/node_modules" && ! -d "$ROOT_DIR/apps/web/node_modules" ]]; then
  echo "SKIP (web chaos tests): install dependencies first with pnpm install"
  exit 0
fi

echo "Running web outage/recovery checks"
bash "$ROOT_DIR/scripts/pnpmw.sh" --filter @portal/web test -- src/lib/web-surface-client.test.ts
