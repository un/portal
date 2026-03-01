# Test Fixtures Package

Deterministic fixtures shared by contract, integration, and end-to-end tests.

## Control-backend fixtures

The `testfixtures` Go package publishes deterministic seeds for control-backend tests.

- `HappyPathControlBackendSeed`: valid users, network, node, policy, active port, lease.
- `FailureInvalidRouteControlBackendSeed`: includes an invalid route key for fixture-load validation failures.
- `FailureCrossTenantPolicyControlBackendSeed`: includes a second-org identity for policy-deny and tenant-isolation tests.
- `FailureAuthRevokedControlBackendSeed`: models rotated token state with explicit revoke event.
- `FailureEnrollmentMisuseControlBackendSeed`: models unenrolled node state for enrollment misuse checks.
- `PolicyRevokeControlBackendSeed`: models policy-deny after policy change and token revoke events.
- `StatusDiagnosticsControlBackendSeed`: includes deterministic audit/diagnostics events used by CLI status and diagnostics regression tests.

All seeds are intended to be loaded into a fresh backend instance per test so tests can run from clean state.
