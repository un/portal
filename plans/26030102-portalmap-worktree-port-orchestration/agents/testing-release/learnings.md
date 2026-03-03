# Local Learnings: testing-release

Track scope: test matrix execution, packaging validation, docs quality gates, and release readiness evidence.
Code-write scope: only `apps/portalmap/**`, optional `packages/portalmap-npm/**`, and this plan folder.

Prepend new entries at the top.

## 2026-03-03 - M7 hardening needs diagnostics-first assertions, not run-path-only failures

- Context: M7 required production hardening for operator workflows (`status`, `doctor`, `gc`) and explicit failure-path validation beyond the runtime launch path.
- Learning: expose the same suffix/env contract surface used by `run` as a standalone diagnostics model (`service_contract`) so operators can see missing suffixes, source conflicts, env collisions, workspace pattern caveats, and env toggle states without spawning child processes.
- Action taken: added diagnostics builders in `apps/portalmap/internal/cli/service_contract.go`, expanded command surfaces in `apps/portalmap/internal/cli/status.go`, `apps/portalmap/internal/cli/doctor.go`, and `apps/portalmap/internal/cli/gc.go`, and added hardening tests in `apps/portalmap/internal/cli/ops_diagnostics_test.go` plus allocator/state/cli failure-path suites.
- Needs cross-track share: yes
- Follow-up: M8 should document `doctor --json` fail/warn semantics and recommended CI policy for repos that intentionally have partial suffix mapping.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
