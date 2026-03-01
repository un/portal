# Cross-Component E2E Validation (M8/Step84)

## Command

`bash scripts/cross-component-e2e.sh`

## Deterministic flow covered

1. Control-backend contract/e2e: `TestConvexE2EMappingSyncAndRealtimeUpdates`
2. CLI command flow: `TestCLIIntegrationMockFlow`
3. Runtime mapping e2e: `TestAgentE2EStaticLocalPortWithMockBackend`, `TestAgentE2EDynamicPortUpdatesWithMockBackend`
4. Relay open/forward/close/deny/revoke e2e: `TestRelayRuntimeE2EOpenForwardCloseDenyRevoke`
5. Web operator integration flow: `src/lib/admin-workflows.integration.test.ts` (runs when Node deps are installed)

## Optional live lane

- `bash scripts/control-backend-live-tests.sh`
- `bash scripts/agent-cli-live-integration-tests.sh`
- `bash scripts/web-live-smoke-tests.sh`

All live checks are env-gated and return `SKIP (live env not configured)` when required secrets are absent.

## Latest execution (local)

- Date: `2026-03-01`
- Result: `PASS` for deterministic Go cross-component flow
- Web deterministic lane: `SKIP (web cross-component e2e): install dependencies first with pnpm install`
- Live lane: safe `SKIP` for all three components because `LIVE_BACKEND_E2E`/live secrets were not configured
