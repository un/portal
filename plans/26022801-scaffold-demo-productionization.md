# Plan: Scaffold and Demo Productionization

## Objective

Replace scaffold and demo-only behavior with production-ready implementations across CLI runtime, relay, control-backend integration, and web surfaces.

This plan focuses on the gaps that are currently functionally present but not production-grade, so work can be parallelized across specialized sub-agents.

## Why now

- Current milestone plans are marked complete, but several paths intentionally remain scaffold/demo.
- These paths block realistic end-to-end operations and production readiness.
- The repository already has strong contracts/tests/docs; this plan converts those into fully wired runtime behavior.

## Scaffold/Demo Inventory (Current)

- `apps/agent-cli/cmd/root.go`
  - `status` and `diagnostics` are scaffold handlers.
- `apps/agent-cli/internal/auth/provider.go`
  - `DemoProvider` token/login flow is static demo behavior.
- `apps/agent-cli/internal/enroll/provider.go`
  - `DemoProvider` bootstrap exchange is static demo behavior.
- `apps/agent-cli/internal/runtime/client.go`
  - `StaticControlPlane` fallback path is scaffold-oriented.
- `apps/relay/internal/relay/service.go`
  - Service process is mostly health endpoints and lifecycle shell; core relay primitives are not fully wired into one production service path.
- `apps/web/src/lib/control-plane.ts`
  - In-memory store powers onboarding/policy/monitoring flows.
- `packages/control-backend/convex/e2e_test.go`
  - E2E currently runs through in-process function store path; live backend validation is limited.
- `scripts/dev-up.sh`
  - Local startup is mock-backend oriented.

## In Scope

- Production auth/enrollment wiring for CLI.
- Production control-plane adapter wiring and environment configuration.
- Production relay service assembly using existing relay components.
- Web flow migration from in-memory state to backend API contracts.
- Status/diagnostics implementation and output contracts.
- Security/observability hardening needed for the above.
- CI and release gates proving non-demo operation.

## Out of Scope

- New product surface areas unrelated to replacing scaffold/demo paths.
- Global multi-region routing or net-new protocol features.
- Fundamental architecture changes to the existing route key/state machine contracts.

## Milestones

- `M1 Inventory and contract lock` - steps `1-9`
- `M2 Control-backend production path` - steps `10-21`
- `M3 CLI auth/enroll/command productionization` - steps `22-34`
- `M4 Runtime production wiring` - steps `35-46`
- `M5 Relay service production wiring` - steps `47-56`
- `M6 Web surface production integration` - steps `57-69`
- `M7 Security, observability, and ops hardening` - steps `70-79`
- `M8 QA, release gates, and rollout` - steps `80-90`

## Parallel Agent Tracks

- `architecture-foundation`: `M1`
- `control-plane-integration`: `M2`
- `agent-cli-runtime`: `M3`, `M4`
- `relay-data-plane`: `M5`
- `web-surfaces`: `M6`
- `security-ops`: `M7`
- `qa-release`: `M8`

## Working Rules for Sub-Agents

- Before starting, read:
  - `plans/26022801-scaffold-demo-productionization/learnings.md`
  - your local track learnings file under `plans/26022801-scaffold-demo-productionization/agents/*/learnings.md`
- After finishing a task, prepend new learnings to your local learnings file.
- If learning impacts another track or shared contracts, copy a short entry into shared learnings.

## Exit Criteria

- No runtime-critical path depends on demo provider logic or in-memory web state.
- CLI status/diagnostics are fully implemented, tested, and operator-usable.
- Relay service path runs authenticated stream open/data/close with metrics/audit hooks wired.
- Control-backend integration supports environment-driven live mode with resilient realtime behavior.
- Web operator flows execute against backend APIs with integration coverage.
- CI includes gates that prove non-demo paths are healthy.
