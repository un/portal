#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

echo "Running deterministic cross-component e2e flow"

go test ./packages/control-backend/convex -run 'TestConvexE2EMappingSyncAndRealtimeUpdates' -count=1
go test ./apps/agent-cli/cmd -run 'TestCLIIntegrationMockFlow' -count=1
go test ./apps/agent-cli/internal/runtime -run 'TestAgentE2EStaticLocalPortWithMockBackend|TestAgentE2EDynamicPortUpdatesWithMockBackend' -count=1
go test ./apps/relay/internal/relay -run 'TestRelayRuntimeE2EOpenForwardCloseDenyRevoke' -count=1

if [[ ! -d "${ROOT_DIR}/node_modules" && ! -d "${ROOT_DIR}/apps/web/node_modules" ]]; then
  echo "SKIP (web cross-component e2e): install dependencies first with pnpm install"
else
  bash "${ROOT_DIR}/scripts/pnpmw.sh" --filter @portal/web test -- src/lib/admin-workflows.integration.test.ts
fi

echo "Running optional live-lane e2e flow"
bash "${ROOT_DIR}/scripts/control-backend-live-tests.sh"
bash "${ROOT_DIR}/scripts/agent-cli-live-integration-tests.sh"
bash "${ROOT_DIR}/scripts/web-live-smoke-tests.sh"
