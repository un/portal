# Agent Collaboration Layout

Use this folder to run sub-agents in parallel for this plan.

Execution constraints for all tracks:

- Runtime implementation language is Go.
- Do not modify existing app/package code elsewhere in the repo.
- Allowed code-write paths only:
  - `apps/portalmap/**` (new Go CLI module)
  - `packages/portalmap-npm/**` (optional npm distribution wrapper)
  - `plans/26030102-portalmap-worktree-port-orchestration/**` (plan docs and artifacts)
- If a step appears to require touching any other path, stop and record a blocker in shared learnings before proceeding.

Before starting work, each agent should read:

- Shared learnings: `../learnings.md`
- Local track learnings: `./<track>/learnings.md`

After finishing work:

- Prepend new learnings to your local track file.
- Copy cross-track learnings into `../learnings.md`.

Tracks:

- `architecture-contracts/`
- `state-locking/`
- `allocator-leases/`
- `cli-runtime/`
- `navigator-http/`
- `env-integration/`
- `testing-release/`

Entry template:

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
