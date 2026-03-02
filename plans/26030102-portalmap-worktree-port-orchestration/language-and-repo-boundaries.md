# Language and Repository Boundaries

## Purpose

Prevent accidental scope creep and ensure all sub-agents implement portalmap as an isolated, Go-first product surface.

## Language Requirement

- Core portalmap runtime is implemented in Go.
- CLI behavior, state management, allocation logic, navigator server, and env injection logic all live in Go packages.
- JavaScript or shell may be used only for npm distribution wrappers, packaging, and test harness glue.

## Allowed Write Paths

- `apps/portalmap/**`
- `packages/portalmap-npm/**` (optional wrapper used to distribute binary on npm)
- `plans/26030102-portalmap-worktree-port-orchestration/**`

## Disallowed Write Paths

- Any existing app/package/runtime code outside the allowed paths.
- Existing production surfaces such as `apps/agent-cli/**`, `apps/relay/**`, `apps/web/**`, and existing packages.

## Exception Policy

- If a task appears to require touching a disallowed path, the sub-agent must:
  1. stop implementation in that area
  2. document the blocker in shared learnings
  3. request explicit owner sign-off before editing

## Integration Strategy Under Isolation

- During implementation, portalmap is developed and tested as a standalone feature surface.
- Cross-repo integration edits are deferred until a dedicated integration phase with explicit approval.

## Review Checklist

- every code change path is under allowed prefixes
- no accidental edits in existing product paths
- PR summary includes a path-scope verification section
