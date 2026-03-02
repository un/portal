# Local Learnings: architecture-contracts

Track scope: product decisions, CLI and config contracts, and architecture boundaries.
Code-write scope: plan files only for this track. Do not edit product code.

Prepend new entries at the top.

## 2026-03-01 - Integration handoff requires reproducible evidence set

- Context: integrator handoff for M1 needs commit list, changed-file inventory, and explicit validation output.
- Learning: using required commands (`go test`, `go run --help`, `git diff`, `git log`) as the source of truth keeps handoff docs deterministic for cherry-pick and merge workflows.
- Action taken: authored `plans/26030102-portalmap-worktree-port-orchestration/m1-integration-handoff.md` with command outputs, M1 step completion mapping, and risk notes for M2.
- Needs cross-track share: yes
- Follow-up: M2 and later tracks should append validation evidence to integration handoff docs before release gate reviews.

## 2026-03-01 - Contract lock now has executable anchors

- Context: M1 exception allowed real Go implementation instead of docs-only output.
- Learning: contract-heavy milestones benefit from shipping parser, schema, and precedence code early because downstream tracks can test against concrete interfaces.
- Action taken: added scaffold and tests under `apps/portalmap` plus step evidence in `plans/26030102-portalmap-worktree-port-orchestration/m1-handoff.md`.
- Needs cross-track share: yes
- Follow-up: state-locking track should keep schema compatibility with `SchemaVersionV1` and extend it via explicit migration paths.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
