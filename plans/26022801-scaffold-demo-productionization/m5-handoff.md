# M5 Handoff - Relay service production wiring (steps 47-56)

Date: 2026-02-28
Milestone: `M5`

## Scope and status audit

- `steps.json` serials `47-56` are `completed=true`.
- Completion-toggle diff audit versus `main` confirms only serials `47-56` changed completion state.
- Changed files are M5-scoped to relay service wiring, stream/data lifecycle, session lease/cleanup loops, metrics/audit, TLS/mTLS, relay e2e/load tests, and M5 docs/learnings.

## Objective-by-objective quality audit (steps 47-56)

- Step 47 (`Add relay control backend wiring`) - PASS
  - Config-driven backend wiring is in `apps/relay/internal/relay/config.go` (`LoadConfigFromEnv`, `Validate`) and `apps/relay/internal/relay/service.go` (`newControlBackend`, `NewServiceWithDeps`).
  - Fail-fast validation is covered in `apps/relay/internal/relay/service_test.go` (`TestServiceRejectsInvalidControlBackendConfig`) and `apps/relay/internal/relay/service_test.go` (`TestServiceConstructsControlBackendFromConfig`).
- Step 48 (`Wire open stream endpoint`) - PASS
  - Endpoint wiring + auth/policy checks are in `apps/relay/internal/relay/service.go` (`handleOpenStream`, `authorizeOpenRequest`).
  - Tenant/policy deny behavior is validated in `apps/relay/internal/relay/service_open_stream_endpoint_test.go` and `apps/relay/internal/relay/open_stream_test.go`.
- Step 49 (`Wire data forwarding endpoint`) - PASS
  - Forwarding + close lifecycle integration is in `apps/relay/internal/relay/service.go` (`handleStreamData`, `handleStreamClose`, `startStreamForwarder`, `closeActiveStream`).
  - Endpoint forwarding/close coverage is in `apps/relay/internal/relay/service_open_stream_endpoint_test.go`.
- Step 50 (`Wire session lease lifecycle`) - PASS
  - Heartbeat/expiry/eviction integration is in `apps/relay/internal/relay/service.go` (`handleSessionOpen`, `handleSessionHeartbeat`, `runSessionMaintenance`) using `SessionRegistry`.
  - Lifecycle coverage is in `apps/relay/internal/relay/service_session_lifecycle_test.go`.
- Step 51 (`Wire warm idle and cleanup scheduler`) - PASS
  - Warm-idle + cleanup integration is in `apps/relay/internal/relay/service.go` and `apps/relay/internal/relay/cleanup_scheduler.go`.
  - Active-stream safety and warm reuse checks are in `apps/relay/internal/relay/service_warm_cleanup_test.go`.
- Step 52 (`Expose relay metrics endpoint`) - PASS
  - Metrics endpoint and production series rendering are in `apps/relay/internal/relay/service.go` (`metricsMux`, `handleMetrics`, `renderMetrics`).
  - Contract series checks are in `apps/relay/internal/relay/service_metrics_endpoint_test.go`.
- Step 53 (`Implement relay audit emitter`) - PASS
  - Structured audit emission is in `apps/relay/internal/relay/audit.go` and `apps/relay/internal/relay/service.go` (`emitAudit`, `auditReasonFromError`).
  - Reason-code behavior and tenant-safe fields are validated in `apps/relay/internal/relay/service_audit_emitter_test.go` and `apps/relay/internal/relay/open_stream_test.go`.
- Step 54 (`Add TLS and mTLS options`) - PASS
  - TLS/mTLS config and startup validation are in `apps/relay/internal/relay/config.go`; runtime reload/failure handling is in `apps/relay/internal/relay/tls.go` and `apps/relay/internal/relay/service.go` (`runTLSReload`, `relay_tls_reload_errors_total`).
  - Positive/negative-path coverage is in `apps/relay/internal/relay/service_tls_test.go`.
- Step 55 (`Relay and runtime e2e scenario`) - PASS
  - Open/forward/close/deny/revoke scenario coverage is in `apps/relay/internal/relay/runtime_e2e_test.go`.
- Step 56 (`Relay load and limit regression`) - PASS
  - Limit guard and burst/no-deadlock regression coverage is in `apps/relay/internal/relay/load_limit_regression_test.go`.

## Contract and compatibility checks

- Cross-tenant deny and policy-deny semantics are unchanged:
  - Cross-tenant deny checks remain in `apps/relay/internal/relay/open_stream_test.go` and `apps/relay/internal/relay/integration_test.go`.
  - Policy-deny typed outcomes remain in `apps/relay/internal/relay/service_open_stream_endpoint_test.go` and `apps/relay/internal/relay/open_stream_test.go`.
- Observability metric names align with ops contracts:
  - Emitted names in `apps/relay/internal/relay/service.go` match `infra/ops/observability/metrics-contract.md` (`relay_open_total`, `relay_close_total`, `relay_error_total`, `relay_open_latency_seconds`, `tunnel_policy_deny_total`).
- Audit reason-code vocabulary remains consistent:
  - Reason mapping in `apps/relay/internal/relay/service.go` and open-stream reasons in `apps/relay/internal/relay/open_stream.go` preserve canonical labels (`policy_denied`, `route_tenant_mismatch`, `token.revoke`, etc).
- Secret-safety checks:
  - Tenant-safe hashed context is enforced via `TenantSafeContext` in `apps/relay/internal/relay/observability.go`.
  - New relay endpoints do not emit raw bearer tokens; auth errors are generic (`relay.auth` invalid-token messaging in `apps/relay/internal/relay/service.go`).

## Files changed

### Code and config

- `apps/relay/.env.example`
- `apps/relay/internal/relay/audit.go`
- `apps/relay/internal/relay/cleanup_scheduler.go`
- `apps/relay/internal/relay/config.go`
- `apps/relay/internal/relay/service.go`
- `apps/relay/internal/relay/tls.go`

### Tests

- `apps/relay/internal/relay/load_limit_regression_test.go`
- `apps/relay/internal/relay/runtime_e2e_test.go`
- `apps/relay/internal/relay/service_audit_emitter_test.go`
- `apps/relay/internal/relay/service_metrics_endpoint_test.go`
- `apps/relay/internal/relay/service_open_stream_endpoint_test.go`
- `apps/relay/internal/relay/service_session_lifecycle_test.go`
- `apps/relay/internal/relay/service_test.go`
- `apps/relay/internal/relay/service_tls_test.go`
- `apps/relay/internal/relay/service_warm_cleanup_test.go`

### Docs and plan metadata

- `plans/26022801-scaffold-demo-productionization/m5-handoff.md`
- `plans/26022801-scaffold-demo-productionization/m5-relay-runtime-wiring.md`
- `plans/26022801-scaffold-demo-productionization/m5-relay-test-evidence.md`
- `plans/26022801-scaffold-demo-productionization/m5-relay-tls-mtls-config.md`
- `plans/26022801-scaffold-demo-productionization/agents/relay-data-plane/learnings.md`
- `plans/26022801-scaffold-demo-productionization/learnings.md`
- `plans/26022801-scaffold-demo-productionization/steps.json`

### Scripts

- None.

## Validation commands and outcomes

- `python3 -m json.tool plans/26022801-scaffold-demo-productionization/steps.json >/dev/null` -> PASS
- `python3` completion-audit script comparing `main` vs `HEAD` (`steps 47-56 complete`, `no completion toggles outside 47-56`) -> PASS
- `go test ./apps/relay/internal/relay/...` -> PASS
- `go test ./apps/relay/internal/relay -run 'TestServiceOpenStreamEndpointAllowsAuthorizedOpen|TestServiceOpenStreamEndpointReturnsTypedPolicyDeny|TestServiceStreamDataEndpointForwardsAndCloses|TestRelayRuntimeE2EOpenForwardCloseDenyRevoke|TestOpenStreamHandlerAuditsCrossTenantDeny|TestRelayIntegrationMultiTenantPortOverlap' -v` -> PASS
- `go test ./apps/relay/internal/relay -run 'TestRelayLimitRegressionEnforcesConcurrencyCaps|TestRelayLoadRegressionBurstOpenForwardCloseNoDeadlock' -v` -> PASS
- `go test ./apps/relay/internal/relay -run 'TestConfigValidateTLSOptions|TestServiceSupportsTLSListener|TestServiceMTLSRejectsUnauthorizedClients|TestTLSCertReloadUpdatesServedCertificate' -v` -> PASS (includes expected unauthorized-client TLS handshake rejection log in mTLS negative path)
- `go test ./apps/relay/internal/relay -run 'TestMetricsEndpointExposesRelaySeries|TestAuditEmitterCapturesPolicyDenyReason|TestAuditEmitterCapturesOpenAndCloseLifecycle|TestOpenStreamHandlerAuditsPolicyBypassDeny' -v` -> PASS
- `go test ./apps/relay/internal/relay -run 'Live|live' -v` -> PASS (`no tests to run`; no relay live-gated suite currently present)
- `go test ./apps/relay/...` -> PASS
- `git status --short` -> PASS (clean tree; no unrelated generated artifacts)

## E2E and load/limit evidence summary

- E2E evidence: `TestRelayRuntimeE2EOpenForwardCloseDenyRevoke` validates open/forward/close success, explicit policy deny, token-revoke-triggered new-open deny, and revoke audit emission.
- Load/limit evidence:
  - `TestRelayLimitRegressionEnforcesConcurrencyCaps` verifies 429 under cap breach and recovery after stream close.
  - `TestRelayLoadRegressionBurstOpenForwardCloseNoDeadlock` verifies burst open/data/close loops complete without deadlock/timeouts.

## TLS/mTLS notes

- Config knobs and examples are documented in `apps/relay/.env.example` and `plans/26022801-scaffold-demo-productionization/m5-relay-tls-mtls-config.md`.
- Startup validation enforces cert/key pairing, mTLS CA requirement, and positive reload interval when TLS is enabled.
- Runtime uses reloadable TLS config (`GetCertificate`/`GetConfigForClient`) and increments `relay_tls_reload_errors_total` on reload failures.

## Key design decisions

- Keep one service path (`Service`) that owns session auth/open/data/close, cleanup, revoke handling, metrics, and audit emission to avoid duplicate state machines.
- Reuse existing relay primitives (`AuthHandshake`, `OpenStreamHandler`, `DataForwarder`, `SessionRegistry`, `WarmIdleCache`, `CleanupScheduler`, `LimitGuard`) instead of adding parallel abstractions.
- Keep backend selection config-driven via `backendruntime.LoadConfig`/`NewBackend` to preserve M2 wiring semantics.
- Preserve deny/revoke observability contracts by emitting canonical metric names and structured audit reason codes.

## Risks and open items for M6/M7/M8

- M6: Web/operator surfaces should consume relay typed error envelopes and reason vocabulary as-is; introducing alternate reason names would fragment incident triage.
- M7: Dashboards/alerts should include new relay counters (`relay_forward_*`, cleanup eviction totals, `relay_tls_reload_errors_total`) while keeping canonical `relay_*` and `tunnel_policy_deny_total` signals primary.
- M8: Release gates should keep M5 deterministic relay suites in CI and add any live-environment validation as explicit env-gated lanes only.

ready for integration: yes
