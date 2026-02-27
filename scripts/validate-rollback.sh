#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

echo "running rollback validation checks"

(
  cd "${ROOT_DIR}"

  echo "relay security and policy deny checks"
  go test ./apps/relay/internal/relay -run 'TestOpenStreamHandlerReturnsPolicyDenied|TestOpenStreamHandlerAuditsCrossTenantDeny|TestOpenStreamHandlerAuditsPolicyBypassDeny|TestOpenStreamHandlerPolicyRevocationDeniesImmediately'

  echo "runtime drain and reconnect stability checks"
  go test ./apps/agent-cli/internal/runtime -run 'TestServerRuntimeDrainRejectsNewAndWaitsForInFlight|TestRevocationWatcherDrainsImmediatelyOnTokenRevoke|TestRevocationWatcherPolicyChangeDrainIsDeterministic|TestRevocationWatcherAuditsRevokeAndPolicyDrain|TestReconnectorBackoffCapsAtMax|TestReconnectorJitterStaysWithinConfiguredBounds'

  echo "control-plane revocation and cross-tenant deny checks"
  go test ./packages/control-backend/convex -run 'TestCrossTenantMappingReadAndPolicyBypassAreDenied|TestTokenRevocationThenMembershipRevokeDeniesAccessQuickly'

  echo "perf sanity after rollback candidate"
  PERF_BENCH_COUNT="${PERF_BENCH_COUNT:-1}" PERF_BENCHTIME="${PERF_BENCHTIME:-10x}" bash scripts/perf-harness.sh
)

echo "rollback validation passed"
