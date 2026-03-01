# Scaffold and Demo Productionization Learnings

Use this shared file for learnings that impact more than one track.

- Prepend new entries at the top.
- Keep entries short and actionable.
- Link to specific files, tests, or commands when possible.

Template:

## 2026-03-01 - Final handoff confidence improves when milestone completion-diff proof is paired with rerun gate evidence

- Agent/Track: qa-release
- Context: M8 final handoff verification for steps 80-90.
- Learning: Showing both completion-toggle diff proof (`main` vs branch) and fresh deterministic/e2e/perf/security command outcomes makes integration-readiness decisions faster and reduces ambiguity around safe-skip live lanes.
- Action taken: Revalidated `steps.json` scope (`changed_serials=[80..90]`, `outside_80_90=[]`), reran M8 command pack, and updated `plans/26022801-scaffold-demo-productionization/m8-handoff.md` with explicit readiness evidence and remaining risks.
- Follow-up: Continue requiring completion-diff proof and rerun command outcomes in future milestone handoffs.

## 2026-03-01 - M8 readiness is strongest when additive CLI-output gates and env-gated live lanes are both enforced in CI

- Agent/Track: qa-release
- Context: Milestone M8 completion for steps 80-90.
- Learning: Release confidence improves when deterministic security/e2e/perf checks stay required in CI, and live backend checks are split by component with explicit safe-skip behavior so missing secrets never masquerade as passing live coverage.
- Action taken: Added `.github/workflows/ci.yml` `security-regression` and `live-integration` jobs, introduced golden + required-path compatibility tests for `agent.status.v1`/`agent.diagnostics.v1`, and published M8 rollout/readiness evidence map in `plans/26022801-scaffold-demo-productionization/m8-handoff.md`.
- Follow-up: Future schema-breaking CLI output changes must ship with explicit schema bumps and migration notes before rollout promotion.

## 2026-03-01 - Security/ops milestones are integration-ready faster when handoff includes both scope-diff proof and runnable ops evidence

- Agent/Track: security-ops
- Context: M7 final handoff verification for steps 70-79.
- Learning: A handoff that combines `steps.json` completion-diff proof (`main` vs branch) with deterministic redaction/probe/chaos command outcomes gives clearer integration confidence than prose-only milestone notes.
- Action taken: Published `plans/26022801-scaffold-demo-productionization/m7-handoff.md` with objective pass/fail audit, safe-skip live-lane evidence, and explicit risk carry-forward for M8.
- Follow-up: Apply the same structure to M8 sign-off, including explicit artifact checks and live-lane gating evidence.

## 2026-03-01 - M7 security hardening is strongest when outage behavior and threat docs share the same evidence map

- Agent/Track: security-ops
- Context: Milestone M7 completion for steps 70-79.
- Learning: Pairing deterministic control-plane outage tests (runtime fail-closed + relay readiness degrade + web typed failure/recovery) with a threat-model addendum that links each threat to concrete tests/runbooks gives faster and safer release decisions than narrative docs alone.
- Action taken: Added `scripts/control-plane-chaos-tests.sh` and `infra/ops/readiness/control-plane-chaos-runbook.md`, published `infra/ops/readiness/threat-model-addendum.md`, and linked threat evidence in readiness docs.
- Follow-up: M8 should add the chaos wrapper as an env-gated CI/release check and require threat-table evidence links for any new attack surface.

## 2026-03-01 - M6 handoff confirms scope-diff plus focused operator-flow tests is the best web readiness signal

- Agent/Track: web-surfaces
- Context: Final M6 handoff verification for steps 57-69.
- Learning: For web integration milestones, reporting `steps.json` toggle diff evidence together with focused operator-flow integration tests (login/onboarding/policy/monitoring/revoke) catches scope drift and quality gaps faster than aggregate test output alone.
- Action taken: Verified only steps `57-69` toggled, reran web lint/typecheck/tests plus focused integration and safe-skip live smoke, and published detailed handoff evidence in `plans/26022801-scaffold-demo-productionization/m6-handoff.md`.
- Follow-up: M7/M8 should preserve this handoff pattern and continue explicit reporting of live-gated lane status (`ran` vs `safe-skip`).

## 2026-03-01 - M6 web track confirms middleware + dual-boundary pattern keeps demo paths out of production routes

- Agent/Track: web-surfaces
- Context: Milestone M6 completion for steps 57-69.
- Learning: Web productionization is more robust when middleware enforces session+tenant scope before protected routes and UI components call only a browser facade backed by typed server-side API contracts.
- Action taken: Replaced in-memory web store with `/api/web/*` route handlers and typed client boundary modules, added optimistic policy rollback + monitoring event reducers + revoke flow tests, and added env-gated live smoke wrapper (`scripts/web-live-smoke-tests.sh`) with safe skip semantics.
- Follow-up: M7/M8 should preserve this boundary split and keep live lanes explicitly env-gated while validating `ControlApiError` envelope fields in observability and CI reports.

## 2026-02-28 - M5 handoff evidence is strongest with completion-flag diffing and focused relay gate reruns

- Agent/Track: relay-data-plane
- Context: Milestone M5 handoff verification for steps 47-56.
- Learning: Comparing `steps.json` completion flags against `main` catches accidental scope toggles reliably, and pairing that with focused relay gates (open/data/close/deny/revoke, load-limit regression, TLS/mTLS positive+negative) provides higher-confidence integration readiness than package-wide tests alone.
- Action taken: Confirmed only `47-56` completion flips, reran targeted relay suites plus broader relay package tests, and validated clean post-run workspace.
- Follow-up: M6/M7/M8 handoffs should keep this dual pattern (scope-diff audit + focused gate reruns) and explicitly report whether live-gated lanes exist.

## 2026-02-28 - M5 relay runtime now enforces revoke-aware stream deny with canonical telemetry

- Agent/Track: relay-data-plane
- Context: Milestone M5 completion for steps 47-56.
- Learning: Relay production wiring is most reliable when revoke topics (`token.revoke`, `policy.change`) flip tenant-scoped new-stream denial in the same service path that emits canonical metrics/audit reason codes (`relay_*`, `tunnel_policy_deny_total`).
- Action taken: Added relay session/open/data/close endpoints with backend-auth wiring, cleanup + warm-idle integration, revoke subscriptions, metrics endpoint, audit emitter, TLS/mTLS support, and e2e/load regression coverage.
- Follow-up: M6/M7/M8 should consume these relay reason codes and metric names directly, and keep live checks env-gated without changing default deterministic lanes.

## 2026-02-28 - M4 runtime health + replay state should stay shared and additive

- Agent/Track: agent-cli-runtime
- Context: Milestone M4 completion for steps 35-46.
- Learning: Persisting runtime cursor and health state in one credential-backed model enables reconnect/drain correctness and keeps `status`/`diagnostics` contracts additive without introducing parallel health schemas.
- Action taken: Wired runtime control-plane bootstrap, replay cursor persistence, revocation-driven drain finalization, discovery publish + lease renewal loops, and soak tests while keeping live checks env-gated.
- Follow-up: M5/M6/M7 should consume existing runtime-health/status surfaces and extend fields additively only unless schema versions are bumped.

## 2026-02-28 - M3 handoff audit keeps CLI integration gates deterministic

- Agent/Track: agent-cli-runtime
- Context: Final handoff verification for M3 steps 22-34.
- Learning: CLI milestone handoff is most reliable when completion toggles are audited against `HEAD`, focused `apps/agent-cli` tests are rerun, and live checks execute through explicit env-gated tests that SKIP safely without secrets.
- Action taken: Verified only steps `22-34` toggled, re-ran auth/enroll/cmd plus status/diagnostics and integration tests, and published `plans/26022801-scaffold-demo-productionization/m3-handoff.md` with risks/open items.
- Follow-up: M4/M5/M6 should preserve this dual-lane validation pattern (default deterministic lane + explicit live-gated lane) for runtime/relay/web integration.

## 2026-02-28 - M3 CLI contract path keeps dual-lane gates intact

- Agent/Track: agent-cli-runtime
- Context: Milestone M3 completion for steps 22-34.
- Learning: CLI productionization is stable when startup preflight consumes M2 backend runtime config/factory wiring directly and live integration coverage remains explicit env-gated (`LIVE_BACKEND_E2E` + required `LIVE_CONTROL_BACKEND_*`) with safe skip behavior.
- Action taken: Replaced demo auth/enroll command paths with mode-split providers, added status/diagnostics schema outputs with token hashing redaction, standardized automation-focused exit codes, and added mock + live-gated CLI integration tests.
- Follow-up: M4/M5/M6 should keep the same gate semantics and avoid adding bespoke env parsing around control-backend startup checks.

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
