# Convex Go Migration Learnings

## 2026-02-27 - Fast-forward integration stayed deterministic on main

- Context: Final integration moved the completed migration branch onto `main` and reran the Go CI-equivalent checks.
- Learning: Keeping migration work as small, step-named commits made final integration conflict-free and preserved clear auditability from plan steps to code changes.
- Action taken: Fast-forwarded `main` to `opencode/glowing-wolf`, reran required package tests plus CI go test/build commands, and verified contract-focused adapter behavior.
- Follow-up: Keep the same step-granular commit pattern for future dependency migrations to reduce merge risk.

## 2026-02-27 - Direct convex-go migration works with DTO boundary and replay-aware subscribe loop

- Context: Replaced the legacy local client path with direct `github.com/get-convex/convex-go/convex` usage (wired to fork via `replace`) for the control-backend Convex adapter.
- Learning: Keeping a strict adapter DTO boundary plus explicit error translation (`convex.ConvexError` data `code` -> `BackendError`) made the refactor clean and preserved contract semantics while removing transport shims.
- Action taken: Rewrote adapter/client seams around Convex Go query/mutation/subscription APIs, implemented reconnect replay filtering (`version > cursor`) in adapter subscribe loop, removed shim code and deleted legacy external module.
- Follow-up: When upstream module publishing stabilizes, swap the fork replace to upstream in one small change and rerun the recorded migration check matrix.

Use this file to capture migration-specific learnings.

- Prepend new entries at the top.
- Keep entries short and actionable.
- Copy cross-track impacts into `plans/26022501-l4-tunnel-multi-tenant-foundation/learnings.md`.

Template:

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Follow-up:
