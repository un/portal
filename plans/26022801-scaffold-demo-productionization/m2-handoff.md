# M2 Handoff - Control-backend production path (steps 10-21)

Date: 2026-02-28
Branch: `opencode/swift-sailor`

## Completed scope (steps 10-21)

- Scope audit: `steps.json` serials `10-21` are `completed=true`.
- Scope safety: diff check confirms only serials `10-21` were toggled in this milestone; no accidental toggles outside this range.
- Step 10: runtime config loader with validation exists in `packages/control-backend/runtime/config.go` with typed `ConfigError` and env parsing helpers.
- Step 11: Convex client factory exists in `packages/control-backend/convex/client_factory.go` with injected build function/token provider support (`WithClientFactoryBuildFnForTests`, `AuthTokenProvider`).
- Step 12: health operation exists in `packages/control-backend/health.go` (`ProbeHealth`) and distinguishes auth vs transport reachability via backend error code mapping.
- Step 13: config-driven mock/live adapter constructor exists in `packages/control-backend/runtime/factory.go` (`NewBackend`) with mode-based wiring and injectable factories.
- Step 14: timeout policy exists and is enforced in `packages/control-backend/convex/adapter_options.go` and `packages/control-backend/convex/adapter.go` (`withTimeout` on query/mutation/subscription open/health).
- Step 15: reconnect policy with bounded backoff/jitter/max-attempts exists in `packages/control-backend/convex/adapter_options.go` and reconnect loop in `packages/control-backend/convex/adapter.go`; deterministic test behavior is provided via `JitterFraction=0` and injectable timing hooks.
- Step 16: telemetry hooks exist in `packages/control-backend/convex/adapter_options.go` and emitters in `packages/control-backend/convex/adapter.go`; emitted payloads include operation/status metadata and do not include token fields.
- Step 17: config validation tests for invalid combinations exist in `packages/control-backend/runtime/config_test.go` (missing live token, malformed endpoint, malformed timeout, reconnect bounds).
- Step 18: live harness is env-gated and safe to skip in `packages/control-backend/convex/live_harness_test.go` and `scripts/control-backend-live-tests.sh`.
- Step 19: replay/cursor live test validates `version > cursor` and strict ordering in `packages/control-backend/convex/live_e2e_test.go`.
- Step 20: contract suite wiring supports dual mode in `packages/control-backend/convex/contract_test.go` plus fixture support in `packages/control-backend/contract/suite.go`.
- Step 21: live mode setup docs are complete/actionable in `plans/26022801-scaffold-demo-productionization/m2-control-backend-live-setup.md` and script docs in `scripts/README.md`.

## Files changed

### Code

- `packages/control-backend/runtime/config.go`
- `packages/control-backend/runtime/factory.go`
- `packages/control-backend/convex/client_factory.go`
- `packages/control-backend/convex/adapter.go`
- `packages/control-backend/convex/adapter_options.go`
- `packages/control-backend/health.go`
- `packages/control-backend/contract/suite.go`

### Tests

- `packages/control-backend/runtime/config_test.go`
- `packages/control-backend/runtime/factory_test.go`
- `packages/control-backend/convex/client_factory_test.go`
- `packages/control-backend/convex/adapter_runtime_test.go`
- `packages/control-backend/convex/live_harness_test.go`
- `packages/control-backend/convex/live_e2e_test.go`
- `packages/control-backend/convex/contract_test.go`
- `packages/control-backend/health_test.go`

### Docs and plan metadata

- `plans/26022801-scaffold-demo-productionization/m2-control-backend-live-setup.md`
- `scripts/README.md`
- `plans/26022801-scaffold-demo-productionization/steps.json`
- `plans/26022801-scaffold-demo-productionization/agents/control-plane-integration/learnings.md`
- `plans/26022801-scaffold-demo-productionization/learnings.md`

### Scripts

- `scripts/control-backend-live-tests.sh`

## Validation commands and outcomes

- `python3 -m json.tool plans/26022801-scaffold-demo-productionization/steps.json >/dev/null` -> PASS
- `python3` audit script for step completion (`10-21` complete, no completed steps outside `1-21`) -> PASS
- `go test ./packages/control-backend/...` -> PASS
- `bash scripts/control-backend-live-tests.sh` (no secrets set) -> PASS (safe SKIP: `LIVE_BACKEND_E2E` not set)
- `go test ./packages/control-backend/convex -run 'TestConvexAdapterContractSuite|TestConvexE2E|Test.*Live' -v` -> PASS (mock mode passes, live mode subtests SKIP safely)
- `git status --short` post-validation -> PASS (no unrelated generated artifacts introduced)

## Env required for live checks

Required gate and auth vars:

- `LIVE_BACKEND_E2E=1`
- `LIVE_CONTROL_BACKEND_ENDPOINT`
- `LIVE_CONTROL_BACKEND_TOKEN`

Required for route/subscription replay slices:

- `LIVE_CONTROL_BACKEND_NETWORK_ID`
- `LIVE_CONTROL_BACKEND_SERVER_NODE_ID`
- `LIVE_CONTROL_BACKEND_REMOTE_PORT`

Optional fixture vars:

- `LIVE_CONTROL_BACKEND_ORG_ID`
- `LIVE_CONTROL_BACKEND_ADVERTISER`
- `LIVE_CONTROL_BACKEND_INVALID_TOKEN`
- `LIVE_CONTROL_BACKEND_EXPECT_POLICY_ALLOW`

## Key design decisions

- One runtime entrypoint for mode/config selection (`runtime.LoadConfig` + `runtime.NewBackend`) to avoid duplicated env parsing in downstream runtime/relay components.
- Convex client creation isolated in `ClientFactory` with typed errors and injection seams for tests.
- Adapter operation policies (timeouts, reconnect/backoff/jitter, telemetry) centralized in `AdapterOptions` to keep behavior explicit and configurable.
- Live validation remains env-gated and fixture-driven so default CI/local paths remain deterministic and secret-safe.
- Contract suite expanded with fixture injection to reuse one assertion surface across mock and live modes.

## Risks and open items (M3/M4/M5)

- M3/M4/M5 integration must consume `runtime.LoadConfig` and `runtime.NewBackend` directly; bespoke env parsing would reintroduce drift.
- Live replay tests rely on stable, org-scoped fixture route keys; shared environments can still introduce non-determinism if route fixtures overlap.
- Jitter randomness path is configurable and injectable, but current deterministic checks primarily exercise `JitterFraction=0`; follow-on tests can add explicit non-zero jitter bounds assertions if needed.

## Ready for integration

ready for integration: yes
