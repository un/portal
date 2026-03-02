# Portalmap Worktree Port Orchestration Learnings

Use this shared file for learnings that impact more than one track.

- Prepend new entries at the top.
- Keep entries concise and actionable.
- Include concrete file paths, commands, and evidence links when possible.

Template:

## 2026-03-01 - M1 integration handoff package finalized

- Agent/Track: architecture-contracts integration handoff
- Context: finalize M1 for integrator cherry-pick or merge without touching disallowed repo areas.
- Learning: keeping implementation and docs scoped to `apps/portalmap/**` plus plan files makes integrator handoff auditable with a single `origin/main...HEAD` diff.
- Action taken: added `plans/26030102-portalmap-worktree-port-orchestration/m1-integration-handoff.md`, reran required validation commands, and verified only steps 1-9 remain completed.
- Follow-up: M2 should start from `apps/portalmap/internal/state/schema.go` and add lock/state mutation behavior without breaking current CLI help and test baseline.

## 2026-03-01 - M1 moved from contracts to executable scaffold

- Agent/Track: implementation sub-agent, architecture-contracts handoff
- Context: owner approved runtime code in M1 to de-risk follow-on milestones.
- Learning: adding `apps/portalmap/go.work` (`use .`) keeps `go test ./...` isolated from root workspace wiring, satisfying repo-boundary constraints.
- Action taken: implemented and tested Go scaffold plus core utilities in `apps/portalmap/internal/*`, and captured evidence in `plans/26030102-portalmap-worktree-port-orchestration/m1-handoff.md`.
- Follow-up: M2 should build lock/state mutators directly on `internal/state/schema.go` and preserve error code contracts from `internal/cli/errors.go`.

## YYYY-MM-DD - <short title>

- Agent/Track:
- Context:
- Learning:
- Action taken:
- Follow-up:
