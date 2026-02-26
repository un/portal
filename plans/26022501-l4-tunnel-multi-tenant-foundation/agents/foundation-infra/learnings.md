# Foundation/Infra Learnings

## 2026-02-26 - Pin Go toolchain at workspace root

- Context: Step 4 required a working Go workspace for relay and agent CLI with shared package resolution.
- Learning: A root `go.work` plus per-module `go.mod` entries keeps runtime binaries and shared contracts independently evolvable while still testable from root.
- Action taken: Added `.go-version`, `go.work`, and Go modules for `apps/relay`, `apps/agent-cli`, and `packages/control-backend`; marked step 4 complete.
- Needs cross-track share: yes
- Follow-up: Keep new Go modules in `go.work` as they are introduced to preserve root-level testability.

## 2026-02-26 - Directory scaffolding enables parallel tracks

- Context: Step 3 required architecture-aligned monorepo layout with discoverable boundaries.
- Learning: Lightweight README placeholders at each area root are enough to unblock parallel agents before code exists.
- Action taken: Added `apps/`, `packages/`, `infra/`, and `scripts/` structure with per-area README files; marked step 3 complete.
- Needs cross-track share: yes
- Follow-up: Keep new code under these boundaries unless a shared contract update requires exceptions.

## 2026-02-26 - Boundary ownership document reduces overlap

- Context: Step 2 required explicit non-overlapping responsibilities across relay, runtime, control plane, and surfaces.
- Learning: Stating both responsibilities and non-responsibilities per system makes interface drift easier to catch in review.
- Action taken: Added `system-boundaries.md` with ownership matrix and cross-system dependency rules; marked step 2 complete.
- Needs cross-track share: yes
- Follow-up: Use this matrix when defining CODEOWNERS and contract test ownership.

## 2026-02-26 - Blocker: no git remote configured

- Context: Post-step push/rebase requirement after S1 commit.
- Learning: This worktree has no configured `origin`, so `git fetch origin && git rebase origin/main` and `git push` cannot run.
- Action taken: Attempted both commands; both failed due missing remote/push destination.
- Needs cross-track share: no
- Follow-up: Integrator should add a remote (or provide alternate sync instructions) before enforcing per-step push/rebase.

## 2026-02-26 - Scope and SLO lock artifact

- Context: Step 1 required explicit scope and measurable targets for early milestones.
- Learning: Capturing first-connect and reliability SLO definitions in one file reduces cross-track interpretation drift.
- Action taken: Added `scope-slos.md` with in-scope, out-of-scope, and measurable objectives; marked step 1 complete.
- Needs cross-track share: yes
- Follow-up: Reference this file when defining protocol and backend contracts in M2.

Track scope: repo scaffolding, CI, protocol package, control-backend interfaces, and shared tooling.

Prepend new entries at the top.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
