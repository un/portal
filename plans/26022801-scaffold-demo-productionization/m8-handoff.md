# M8 Handoff - QA, release, and rollout (steps 80-90)

Date: 2026-03-01
Milestone: `M8`
Branch/worktree: `opencode/jolly-mountain`

## Completed scope (steps 80-90)

- `steps.json` serials `80-90` are `completed=true`.
- Completion-toggle diff audit against `main` shows exactly `changed_serials=[80,81,82,83,84,85,86,87,88,89,90]`.
- No accidental scope drift in completion flags (`outside_80_90=[]`).
- M8 changes are scoped to CI/release gates, deterministic fixtures, status/diagnostics golden+compat tests, E2E/perf/security evidence, rollout/cutover docs, migration notes, and final readiness sign-off.

## Objective-by-objective quality audit (steps 80-90)

- Step 80 (`Add CI live integration job`) - PASS
  - `.github/workflows/ci.yml` contains `live-integration` job limited to trusted lanes (`workflow_dispatch` or `refs/heads/main`).
  - Live checks are component-owned and env-gated (`scripts/control-backend-live-tests.sh`, `scripts/agent-cli-live-integration-tests.sh`, `scripts/web-live-smoke-tests.sh`) with explicit safe-skip behavior.

- Step 81 (`Expand deterministic fixtures`) - PASS
  - Added reusable fixture seeds for auth revoke, enrollment misuse, policy revoke, and status/diagnostics (`packages/test-fixtures/control_backend.go`).
  - Added fixture intent docs (`packages/test-fixtures/README.md`) and regression coverage (`packages/control-backend/mock/test_fixtures_regression_test.go`, `packages/test-fixtures/control_backend_test.go`).

- Step 82 (`Add status diagnostics golden tests`) - PASS
  - Added golden tests (`apps/agent-cli/cmd/status_diagnostics_golden_test.go`) for status/diagnostics in human+json formats.
  - Added deterministic snapshots under `apps/agent-cli/cmd/testdata/`.

- Step 83 (`Add CLI output compatibility tests`) - PASS
  - Added required-path compatibility assertions for machine-readable json in `apps/agent-cli/cmd/status_diagnostics_golden_test.go`.
  - Updated compatibility/versioning policy and gate command in `plans/26022801-scaffold-demo-productionization/status-diagnostics-schema.md`.

- Step 84 (`Run cross-component E2E flow`) - PASS
  - Added `scripts/cross-component-e2e.sh` deterministic flow and optional live-lane chaining.
  - Published evidence and latest run status in `infra/ops/readiness/cross-component-e2e-evidence.md`.

- Step 85 (`Run performance regression baseline`) - PASS
  - Baseline command + thresholds + artifact references documented in `infra/ops/readiness/performance-regression-baseline.md`.
  - Methodology remains comparable through fixed harness knobs (`PERF_BENCH_COUNT`, `PERF_BENCHTIME`) and recorded artifact outputs.

- Step 86 (`Run security regression suite`) - PASS
  - Added deterministic suite wrapper (`scripts/security-regression-suite.sh`) covering cross-tenant deny, revocation behavior, diagnostics redaction, and outage checks.
  - Added evidence doc (`infra/ops/readiness/security-regression-evidence.md`) and CI gate (`security-regression` job in `.github/workflows/ci.yml`).

- Step 87 (`Create scaffold removal cutover checklist`) - PASS
  - Added executable checklist with owners, command pack, rollback anchors, and runtime-path checks in `infra/ops/rollout/scaffold-removal-cutover-checklist.md`.

- Step 88 (`Create staged rollout plan`) - PASS
  - Added explicit staged rollout boundaries, promotion criteria, failure triggers, and rollback criteria in `infra/ops/rollout/canary-rollout-plan.md`.
  - Updated stage execution runbook with concrete command pack and evidence requirements in `infra/ops/rollout/canary-runbook.md`.

- Step 89 (`Publish operator migration notes`) - PASS
  - Added migration command map, behavior changes, failure-mode updates, and troubleshooting links in `infra/ops/readiness/operator-migration-notes.md`.

- Step 90 (`Final readiness sign-off`) - PASS
  - Readiness checklist captures gate evidence links and sign-off decision in `infra/ops/readiness/production-readiness-checklist.md`.

## Files changed (M8)

### Workflows and scripts

- `.github/workflows/ci.yml`
- `scripts/agent-cli-live-integration-tests.sh`
- `scripts/cross-component-e2e.sh`
- `scripts/security-regression-suite.sh`
- `scripts/README.md`

### Code and tests

- `apps/agent-cli/cmd/integration_test.go`
- `apps/agent-cli/cmd/status_diagnostics_golden_test.go`
- `apps/agent-cli/cmd/testdata/status-json.golden`
- `apps/agent-cli/cmd/testdata/status-human.golden`
- `apps/agent-cli/cmd/testdata/diagnostics-json.golden`
- `apps/agent-cli/cmd/testdata/diagnostics-human.golden`
- `packages/test-fixtures/control_backend.go`
- `packages/test-fixtures/control_backend_test.go`
- `packages/test-fixtures/README.md`
- `packages/control-backend/mock/test_fixtures_regression_test.go`

### Readiness, rollout, and plan docs

- `infra/ops/readiness/cross-component-e2e-evidence.md`
- `infra/ops/readiness/performance-regression-baseline.md`
- `infra/ops/readiness/security-regression-evidence.md`
- `infra/ops/readiness/operator-migration-notes.md`
- `infra/ops/readiness/rollback-validation.md`
- `infra/ops/readiness/production-readiness-checklist.md`
- `infra/ops/rollout/scaffold-removal-cutover-checklist.md`
- `infra/ops/rollout/canary-rollout-plan.md`
- `infra/ops/rollout/canary-runbook.md`
- `infra/README.md`
- `plans/26022801-scaffold-demo-productionization/integration-test-tiers.md`
- `plans/26022801-scaffold-demo-productionization/status-diagnostics-schema.md`
- `plans/26022801-scaffold-demo-productionization/steps.json`
- `plans/26022801-scaffold-demo-productionization/m8-handoff.md`
- `plans/26022801-scaffold-demo-productionization/agents/qa-release/learnings.md`
- `plans/26022801-scaffold-demo-productionization/learnings.md`

## Validation commands and outcomes

- `python3 -m json.tool plans/26022801-scaffold-demo-productionization/steps.json >/dev/null` -> PASS
- Python completion-diff audit (`main` vs `HEAD`) -> PASS (`changed_serials=[80..90]`, `outside_80_90=[]`, `all_80_90_true=True`)
- `go test ./packages/test-fixtures ./packages/control-backend/mock -count=1` -> PASS
- `go test ./apps/agent-cli/cmd -run 'TestStatusDiagnosticsGoldenOutputs|TestStatusJSONCompatibilityRequiredPaths|TestDiagnosticsJSONCompatibilityRequiredPaths|TestCLIIntegrationLiveModeEnvGated' -count=1` -> PASS
- `bash scripts/security-regression-suite.sh` -> PASS (runtime/relay/control-backend/CLI checks green; web chaos lane safe-skip without Node deps)
- `bash scripts/cross-component-e2e.sh` -> PASS (deterministic Go slices green; web deterministic lane safe-skip without Node deps; live lanes safe-skip without live env)
- `PERF_BENCH_COUNT=3 PERF_BENCHTIME=20x bash scripts/perf-harness.sh` -> PASS (`.tmp/perf-harness/perf-harness-20260301T172610Z.txt`)
- `bash scripts/validate-rollback.sh` -> PASS (`.tmp/perf-harness/perf-harness-20260301T172637Z.txt`)
- `bash scripts/control-backend-live-tests.sh` -> PASS (safe `SKIP` without live env)
- `bash scripts/agent-cli-live-integration-tests.sh` -> PASS (safe `SKIP` without live env)
- `bash scripts/web-live-smoke-tests.sh` -> PASS (safe `SKIP` without live env)
- `ruby -e "require 'yaml'; YAML.load_file('.github/workflows/ci.yml'); YAML.load_file('.github/workflows/perf-nightly.yml'); puts 'yaml-ok'"` -> PASS
- Secret-pattern scan (`BEGIN PRIVATE KEY|AKIA|ghp_|xoxb-|AIza|tok_live_|control-secret-token`) -> PASS for production docs/scripts/workflows; only deterministic test fixtures/assertions matched.
- `git status --short` post-validation -> PASS (only expected M8 files changed; no unrelated generated artifacts)

## Evidence summary (E2E, perf, security gates)

- E2E: deterministic cross-component path is green across control-backend, CLI, runtime, and relay; web deterministic slice is documented safe-skip when Node deps are absent; live slices are documented safe-skip without `LIVE_*` env.
- Perf: baseline harness run is recorded with comparable knobs and artifact output, with first-connect and warm-idle metrics remaining under rollout thresholds.
- Security: regression suite + chaos checks are green for deterministic lanes; live/web env-dependent lanes are explicitly marked safe-skip rather than silently passing.

## Cutover and staged rollout readiness

- Cutover checklist is concrete and executable (`infra/ops/rollout/scaffold-removal-cutover-checklist.md`) with owners, rollback checkpoints, and exact command references.
- Staged rollout plan defines explicit stage boundaries and deterministic promote/rollback criteria (`infra/ops/rollout/canary-rollout-plan.md`).
- Stage runbook uses a concrete pre-stage command pack and required evidence list (`infra/ops/rollout/canary-runbook.md`).
- Final readiness checklist links all gate evidence and records sign-off (`infra/ops/readiness/production-readiness-checklist.md`).

## Remaining risks

- Live integration lanes require trusted CI secrets; this environment validated safe-skip semantics but not secret-backed execution.
- Web deterministic e2e/chaos slices require Node dependencies locally (`pnpm install`) to move from safe-skip to full execution.
- CLI machine-readable contracts remain `v1` and additive-only; any field removal/rename must ship with schema bump + migration callouts.

ready for integration: yes
