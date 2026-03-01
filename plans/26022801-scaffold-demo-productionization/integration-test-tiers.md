# M1 Step 8 - Integration Test Tier Contract

Date locked: 2026-02-28
Contract version: `test-tiers-v1`

This document defines tier boundaries, CI gating, and command entrypoints for scaffold/demo productionization validation.

## Tier Definitions

| Tier | Purpose | Includes | Excludes | Runtime budget |
| --- | --- | --- | --- | --- |
| `T0-unit` | Fast local correctness checks | package-level unit tests and pure logic tests in Go/TS | network calls, cross-process orchestration | <= 5 min |
| `T1-contract` | API/DTO/behavior contract lock | control-backend contract suite, schema/golden contract checks | live backend credentials | <= 8 min |
| `T2-integration-mock` | multi-component integration using mock/in-memory backends | CLI+relay+web integration tests, foundation smoke workflow | live backend external dependency | <= 15 min |
| `T3-live-backend` | verify production wiring against live backend | env-gated live adapter tests and web/CLI smoke in live mode | runs without live secrets | <= 20 min |

## Command Entrypoints

### `T0-unit`

- Go:
  - `go test ./apps/relay/... ./apps/agent-cli/... ./packages/control-backend/...`
- Web:
  - `pnpm lint`
  - `pnpm typecheck`
  - `pnpm test`

### `T1-contract`

- Control-backend contract and schema checks:
  - `go test ./packages/control-backend/...`
- Protocol/schema checks:
  - `pnpm test:protocol`
- Status/diagnostics schema/golden checks (when implemented):
  - `go test ./apps/agent-cli/cmd -run 'TestStatus|TestDiagnostics|TestCLIOutputCompatibility'`

### `T2-integration-mock`

- Foundation smoke workflow:
  - `bash scripts/dev-smoke.sh`
- Focused integration slices (recommended for local debugging):
  - `go test ./apps/agent-cli/cmd/...`
  - `go test ./apps/relay/internal/relay/...`
  - `pnpm test --filter @portal/web`

### `T3-live-backend` (env-gated)

- Gate variable: `LIVE_BACKEND_E2E=1`
- Required env when enabled: `LIVE_CONTROL_BACKEND_ENDPOINT`, `LIVE_CONTROL_BACKEND_TOKEN`
- Entrypoints:
  - `bash scripts/control-backend-live-tests.sh`
  - `bash scripts/agent-cli-live-integration-tests.sh`
  - `bash scripts/web-live-smoke-tests.sh`

If live env is absent, `T3` tests must skip with explicit `SKIP (live env not configured)` message, not fail.

## CI Gating Strategy

| CI context | Required tiers | Optional tiers |
| --- | --- | --- |
| Pull request | `T0-unit`, `T1-contract`, `T2-integration-mock` | `T3-live-backend` manual on trusted branches |
| Push to `main` | `T0-unit`, `T1-contract`, `T2-integration-mock`, `T3-live-backend` (env-gated safe skip) | none |
| Nightly | perf harness (`scripts/perf-harness.sh`) | `T3-live-backend` via manual dispatch of `ci` workflow |

Current CI mapping:

- `.github/workflows/ci.yml`: covers `T0`, `T1`, and `T2` via `go`, `web`, `foundation-smoke`, and `security-regression` jobs.
- `.github/workflows/ci.yml`: `live-integration` job runs `T3` checks on trusted lanes (`main` and manual dispatch), and safely skips if live env/secrets are not configured.
- `.github/workflows/perf-nightly.yml`: runs perf baseline harness and stores benchmark artifacts.

## Flake and Failure Policy

1. `T0` and `T1` are non-flaky and block merge.
2. `T2` failures block merge unless incident override is documented.
3. `T3` failures block promotion to production, but not local developer iteration.
4. Retrying a failed tier is allowed once; persistent failure requires issue ownership assignment before merge.

## Ownership

- `qa-release`: tier orchestration, CI workflow wiring, runtime budgets.
- `control-plane-integration`: live backend test harness reliability.
- `agent-cli-runtime`, `relay-data-plane`, `web-surfaces`: integration coverage per component.
- `architecture-foundation`: contract governance for tier boundaries and gate policy.
