# Local Learnings: control-plane-integration

Track scope: live adapter wiring, Convex integration behavior, realtime replay, and contract parity.

Prepend new entries at the top.

## 2026-02-28 - M2 handoff audit validates integration package

- Context: Final handoff review for M2 (steps 10-21) before downstream integration.
- Learning: Keep live-check entrypoints executable without secrets (`SKIP` + exit 0) so branch/CI validation can always run mock plus gated slices safely.
- Action taken: Verified step-scope toggles (`10-21` only), ran `go test ./packages/control-backend/...`, and validated live-gated commands in safe-skip mode.
- Needs cross-track share: yes
- Follow-up: M3/M4/M5 should keep this dual-lane pattern (default deterministic tests + explicit live-gated lane) when wiring runtime and relay startup.

## 2026-02-28 - Keep live tests env-gated with route fixture vars

- Context: Completed M2 steps 10-21 for runtime config loading, dual-mode wiring, timeout/reconnect policy, telemetry hooks, and live harness coverage.
- Learning: Live adapter contract/replay checks are reliable only when endpoint/token gating is paired with explicit route fixture vars (`LIVE_CONTROL_BACKEND_NETWORK_ID`, `LIVE_CONTROL_BACKEND_SERVER_NODE_ID`, `LIVE_CONTROL_BACKEND_REMOTE_PORT`) so tests can emit and verify scoped events deterministically.
- Action taken: Added `packages/control-backend/runtime` config+factory, added live-gated harness/replay/dual-mode tests in `packages/control-backend/convex`, and documented setup/troubleshooting in `plans/26022801-scaffold-demo-productionization/m2-control-backend-live-setup.md` plus `scripts/control-backend-live-tests.sh`.
- Needs cross-track share: yes
- Follow-up: M3/M4/M5 runtime and relay startup paths should consume `runtime.LoadConfig` + `runtime.NewBackend` directly instead of bespoke env parsing.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
