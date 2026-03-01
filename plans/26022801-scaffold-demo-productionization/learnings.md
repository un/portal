# Scaffold and Demo Productionization Learnings

Use this shared file for learnings that impact more than one track.

- Prepend new entries at the top.
- Keep entries short and actionable.
- Link to specific files, tests, or commands when possible.

Template:

## 2026-02-28 - M2 handoff confirms dual-lane validation contract

- Agent/Track: control-plane-integration
- Context: Integration handoff audit for M2 steps 10-21.
- Learning: Production-ready control-backend work should ship with both deterministic default tests and explicit env-gated live commands that safe-skip when secrets are absent.
- Action taken: Added and validated `scripts/control-backend-live-tests.sh` skip-safe behavior, verified focused control-backend test coverage, and published M2 handoff evidence.
- Follow-up: M3/M4/M5 should preserve the same gate semantics when wiring runtime/relay startup and CI lanes.

## 2026-02-28 - M2 dual-mode backend wiring with live-gated contracts

- Agent/Track: control-plane-integration
- Context: Milestone M2 completion for steps 10-21.
- Learning: A stable production path needs one shared control-backend config+factory entrypoint (`runtime.LoadConfig` + `runtime.NewBackend`) while live adapter verification must remain env-gated and explicitly fixture-driven for route/subscription tests.
- Action taken: Added runtime config validation and backend constructor wiring, Convex client factory + adapter timeout/reconnect/telemetry policies, live harness/replay/dual-mode contract tests, and live setup docs/scripts.
- Follow-up: M3/M4/M5 should integrate the runtime factory and preserve the same live gating contract (`LIVE_BACKEND_E2E` and required `LIVE_CONTROL_BACKEND_*` vars) in startup and CI wiring.

## 2026-02-28 - M1 contract baseline frozen

- Agent/Track: architecture-foundation
- Context: Milestone M1 completion for steps 1-9.
- Learning: Keeping scaffold inventory, API/env/session/enrollment/status schemas, test tiers, and dependency ownership in separate locked docs gives each downstream track a concrete implementation contract with minimal ambiguity.
- Action taken: Added M1 contract artifacts in `plans/26022801-scaffold-demo-productionization/` and set `steps.json` serials `1-9` to completed.
- Follow-up: All M2+ PRs should cite the relevant M1 contract file(s) when making behavior changes.

## YYYY-MM-DD - <short title>

- Agent/Track:
- Context:
- Learning:
- Action taken:
- Follow-up:
