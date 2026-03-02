# Portalmap Worktree Port Orchestration Learnings

Use this shared file for learnings that impact more than one track.

- Prepend new entries at the top.
- Keep entries concise and actionable.
- Include concrete file paths, commands, and evidence links when possible.

Template:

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
