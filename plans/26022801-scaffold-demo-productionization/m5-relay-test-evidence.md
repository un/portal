# M5 Relay Test Evidence

Date: 2026-02-28
Milestone: `M5` (steps 47-56)

## Command evidence

- `python3 -m json.tool plans/26022801-scaffold-demo-productionization/steps.json >/dev/null` -> PASS
- `go test ./apps/relay/internal/relay/...` -> PASS
- `go test ./apps/relay/internal/relay -run 'TestRelayRuntimeE2EOpenForwardCloseDenyRevoke|TestRelayLimitRegressionEnforcesConcurrencyCaps|TestRelayLoadRegressionBurstOpenForwardCloseNoDeadlock|TestMetricsEndpointExposesRelaySeries|TestAuditEmitterCapturesPolicyDenyReason|TestAuditEmitterCapturesOpenAndCloseLifecycle|TestServiceSupportsTLSListener|TestServiceMTLSRejectsUnauthorizedClients|TestTLSCertReloadUpdatesServedCertificate' -v` -> PASS
- `go test ./apps/relay/...` -> PASS

## Covered acceptance areas

- Step 47: control backend config and construction tests.
- Step 48: open-stream endpoint auth/policy/typed-deny tests.
- Step 49: forwarding + close lifecycle endpoint tests.
- Step 50: session lease heartbeat and stale-eviction tests.
- Step 51: warm-idle reuse and cleanup safety tests.
- Step 52: metrics endpoint contract and method behavior tests.
- Step 53: audit deny-reason and lifecycle event tests.
- Step 54: TLS listener, mTLS deny, and cert reload tests.
- Step 55: end-to-end open/forward/close/deny/revoke test.
- Step 56: limit guard and burst no-deadlock regression tests.

## Notes

- Live-network dependency is not required for this M5 suite.
- No env-gated relay live tests were introduced in this milestone.
