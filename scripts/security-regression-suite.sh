#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

echo "Running deterministic security regression checks"

go test ./apps/relay/internal/relay -run 'TestOpenStreamHandlerReturnsPolicyDenied|TestOpenStreamHandlerAuditsCrossTenantDeny|TestOpenStreamHandlerAuditsPolicyBypassDeny|TestOpenStreamHandlerPolicyRevocationDeniesImmediately' -count=1
go test ./apps/agent-cli/internal/runtime -run 'TestServerRuntimeDrainRejectsNewAndWaitsForInFlight|TestRevocationWatcherDrainsImmediatelyOnTokenRevoke|TestRevocationWatcherPolicyChangeDrainIsDeterministic|TestRevocationWatcherAuditsRevokeAndPolicyDrain|TestClientRuntimeFailsWhenControlPlaneUnavailable' -count=1
go test ./apps/agent-cli/cmd -run 'TestDiagnosticsJSONRedactsSecretsByDefault|TestDiagnosticsUnsafeNoRedactStillMasksTokens|TestStatusJSONCompatibilityRequiredPaths|TestDiagnosticsJSONCompatibilityRequiredPaths' -count=1
go test ./packages/control-backend/convex -run 'TestCrossTenantMappingReadAndPolicyBypassAreDenied|TestTokenRevocationThenMembershipRevokeDeniesAccessQuickly' -count=1

echo "Running outage and degrade security checks"
bash "${ROOT_DIR}/scripts/control-plane-chaos-tests.sh"
