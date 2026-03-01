# Local Learnings: qa-release

Track scope: CI gates, fixture expansion, E2E validation, release cutover checklist, and staged rollout execution.

Prepend new entries at the top.

## 2026-03-01 - Handoff audits are safer when scope-diff proof and rerun evidence are recorded together

- Context: M8 final handoff verification for steps 80-90.
- Learning: The cleanest release handoff combines `main` vs branch completion-toggle proof with a rerun of fixture/golden/compat/security/e2e/perf/rollback command pack so scope correctness and gate health are both auditable.
- Action taken: Revalidated `steps.json` completion diffs (`outside_80_90=[]`), reran focused M8 gates, and refreshed `plans/26022801-scaffold-demo-productionization/m8-handoff.md` with command outcomes and residual-risk notes.
- Needs cross-track share: yes
- Follow-up: Keep this proof-plus-rerun pattern for all milestone handoffs to prevent accidental scope drift.

## 2026-03-01 - Release gates are clearer when CI separates component-owned live steps and keeps deterministic suites first-class

- Context: M8 implementation for steps 80-90.
- Learning: A live lane is safer and easier to triage when each component (control-backend, CLI, web) has its own env-gated CI step, while deterministic cross-component/security/perf gates remain mandatory regardless of secret availability.
- Action taken: Added `live-integration` and `security-regression` jobs in `.github/workflows/ci.yml`, added runnable wrappers (`scripts/agent-cli-live-integration-tests.sh`, `scripts/cross-component-e2e.sh`, `scripts/security-regression-suite.sh`), and recorded evidence docs plus final readiness sign-off.
- Needs cross-track share: yes
- Follow-up: Keep live lane secrets managed in trusted CI contexts and re-run the optional live slices before each production promotion window.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
