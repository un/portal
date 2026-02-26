# Foundation/Infra Learnings

## 2026-02-26 - Published reusable dev fixture seeds

- Context: Step 24 required deterministic fixtures for users, networks, nodes, policies, and ports with happy/failure coverage.
- Learning: Centralizing fixture seeds in a dedicated package allows contract/unit tests to start from clean state with consistent entity topology.
- Action taken: Added `packages/test-fixtures` Go module with happy-path and failure-path control-backend seeds, documented usage, wired mock tests to load shared seeds, and marked step 24 complete.
- Needs cross-track share: yes
- Follow-up: Relay/runtime/control tracks should reuse `packages/test-fixtures` seeds instead of ad hoc inline test data.

## 2026-02-26 - Reusable backend adapter contract suite established

- Context: Step 23 required a shared contract test suite for current and future backend adapters.
- Learning: Keeping adapter-neutral tests in a dedicated package makes parity checks reusable for mock and Convex implementations.
- Action taken: Added `contract` suite, wired mock adapter contract tests, and verified package-level go tests; marked step 23 complete.
- Needs cross-track share: yes
- Follow-up: Convex adapter work should run the same suite without modifying test semantics.

## 2026-02-26 - Mock subscriptions now support deterministic replay

- Context: Step 22 required realtime event ordering and reconnect-testable behavior for key control events.
- Learning: Event version counters plus `SubscribeFrom` replay support make reconnect semantics deterministic and easy to test.
- Action taken: Added subscription stream methods, policy/active-port/token event publishing, and subscription event-order tests; marked step 22 complete.
- Needs cross-track share: yes
- Follow-up: Step 23 should include these replay semantics in shared backend contract tests.

## 2026-02-26 - Mock mutations are idempotent and lease-safe

- Context: Step 21 required active-port, lease, and enrollment mutations with consistent behavior.
- Learning: Treating upsert/delete operations as idempotent by canonical key makes sync-applier retries safe.
- Action taken: Added mutation methods for active ports, leases, and enrollment state plus mutation-focused tests; marked step 21 complete.
- Needs cross-track share: yes
- Follow-up: Step 22 should expose deterministic event subscriptions over these mutation events.

## 2026-02-26 - Mock query layer now enforces tenant scope

- Context: Step 20 required route/policy/active-port query methods with tenant-safe behavior.
- Learning: Implementing query filtering directly over canonicalized route keys prevents accidental cross-tenant reads.
- Action taken: Added query methods and unit tests for route lookup, policy reads, active-port retrieval, and network scoping; marked step 20 complete.
- Needs cross-track share: yes
- Follow-up: Step 21 mutations should preserve the same canonical key and tenant checks.

## 2026-02-26 - Mock storage foundation supports deterministic fixtures

- Context: Step 19 required in-memory backend storage with easy fixture loading and no external dependencies.
- Learning: Using fixture slices plus sorted snapshot output gives deterministic assertions while keeping internal maps efficient.
- Action taken: Added `mock` storage primitives, fixture loader, deterministic snapshot logic, and storage tests; marked step 19 complete.
- Needs cross-track share: yes
- Follow-up: Step 20 should layer query methods on this storage without bypassing canonical route-key handling.

## 2026-02-26 - Typed backend errors now encode retry policy

- Context: Step 18 required exhaustive error categories with explicit retry semantics and mapping tests.
- Learning: Centralizing code-to-retry mapping in one helper (`RetryCategoryForCode`) prevents inconsistent retry behavior across adapters.
- Action taken: Added `BackendError`, code/retry model docs, and unit tests for wrapping/mapping behavior; marked step 18 complete.
- Needs cross-track share: yes
- Follow-up: Mock and Convex adapters should wrap all external failures via `WrapError`.

## 2026-02-26 - ControlBackend operations now split by concern

- Context: Step 17 required complete interface coverage and explicit method semantics.
- Learning: Embedding focused sub-interfaces (auth, mapping, policy, active ports, leases, realtime) clarifies adapter responsibilities and testing scope.
- Action taken: Expanded `ControlBackend` into concern-specific interfaces, documented semantics in `contracts.md`, and updated compile-checked examples; marked step 17 complete.
- Needs cross-track share: yes
- Follow-up: Step 18 should bind typed error categories to these interface operations.

## 2026-02-26 - Protocol contract tests cover schema and compatibility

- Context: Step 16 required automated protocol contract coverage for encode/decode, validation failures, and compatibility behavior.
- Learning: Node built-in test runner plus Ajv gives fast schema contract coverage without adding runtime coupling to Go components.
- Action taken: Added `@tidy-planet/protocol` test workspace with codec/negotiation tests and integrated it into `dev-smoke.sh`; marked step 16 complete.
- Needs cross-track share: yes
- Follow-up: Keep schema changes paired with contract test updates to preserve compatibility guarantees.

## 2026-02-26 - Wire schemas finalized with negotiation strategy

- Context: Step 15 required field-complete message schemas and explicit compatibility behavior.
- Learning: Keeping negotiation and compatibility guidance in dedicated docs next to JSON schemas helps prevent implicit protocol assumptions.
- Action taken: Finalized v0alpha1 schemas for open/data/close/renew/error/version-negotiation and added compatibility notes; marked step 15 complete.
- Needs cross-track share: yes
- Follow-up: Step 16 tests should validate both valid envelopes and strict rejection paths against these schemas.

## 2026-02-26 - State transition contract codified

- Context: Step 14 required finalized lifecycle transitions, ownership clarity, and invalid transition rejection.
- Learning: Explicit transition tables in docs plus a shared validation helper make invalid state jumps testable before runtime integration.
- Action taken: Added `connection-state-machine.md`, transition validator code/tests, and updated package docs; marked step 14 complete.
- Needs cross-track share: yes
- Follow-up: Runtime implementation should call `ValidateConnectionTransition` before mutating per-route state.

## 2026-02-26 - Route key contract now machine-checkable

- Context: Step 13 required canonical route key format and strict normalization rules.
- Learning: Pairing a written contract with helper functions/tests reduces drift between documentation and runtime key handling.
- Action taken: Added `route-key-contract.md` plus `NormalizeRouteKey`/`CanonicalRouteKey` helpers and tests; marked step 13 complete.
- Needs cross-track share: yes
- Follow-up: Relay/runtime lookup paths should use canonicalized keys before map/table operations.

## 2026-02-26 - Foundation smoke suite wired to CI

- Context: Step 12 required baseline smoke coverage for builds, lint, and startup behavior.
- Learning: Keeping smoke execution in a single script (`dev-smoke.sh`) and invoking it in CI avoids drift between local and CI verification.
- Action taken: Added `foundation-smoke` CI job and executed smoke workflow locally; updated required checks and marked step 12 complete.
- Needs cross-track share: yes
- Follow-up: Subsequent milestones should extend `dev-smoke.sh` instead of creating duplicate smoke entrypoints.

## 2026-02-26 - Local bootstrap and smoke scripts standardized

- Context: Step 11 required one-command local startup plus documented smoke workflow.
- Learning: A `--check` mode on bootstrap scripts makes it easy to validate startup behavior in CI-like runs without long-lived processes.
- Action taken: Added `dev-up.sh`, `dev-smoke.sh`, and `mock-control-backend.py`; updated relay to expose `/healthz`; documented prerequisites and usage; marked step 11 complete.
- Needs cross-track share: yes
- Follow-up: Step 12 should call `dev-smoke.sh` as the baseline foundation smoke gate.

## 2026-02-26 - Env templates and secret guardrails in place

- Context: Step 10 required template-driven env setup and explicit secret handling instructions.
- Learning: Keeping per-app `.env.example` files plus one central guidance doc reduces accidental secret sprawl across tracks.
- Action taken: Added root/app env templates, `.gitignore` env protections, and `infra/secrets-guidance.md`; marked step 10 complete.
- Needs cross-track share: yes
- Follow-up: Future runtime changes should update the relevant `.env.example` and CI secret name list together.

## 2026-02-26 - CODEOWNERS paths now guard sensitive contracts

- Context: Step 9 required explicit ownership and review gates for protocol/security/control boundaries.
- Learning: Pairing `.github/CODEOWNERS` with a branch-protection checklist keeps repository policy auditable in-repo.
- Action taken: Added CODEOWNERS rules for protocol, control-backend, infra, and workflows plus review gate documentation; marked step 9 complete.
- Needs cross-track share: yes
- Follow-up: Integrator should map team slugs to real GitHub teams and enable branch protection settings.

## 2026-02-26 - Root CI matrix now enforces language gates

- Context: Step 8 required CI checks across Go, TypeScript, and iOS-touching paths.
- Learning: Explicit job names (`go`, `web`, `ios-touch`) make branch-protection wiring simple and predictable.
- Action taken: Added `.github/workflows/ci.yml`, required-check documentation, and `scripts/check-ios-touch.sh`; marked step 8 complete.
- Needs cross-track share: yes
- Follow-up: Step 9 should align CODEOWNERS with these CI boundaries.

## 2026-02-26 - Backend interface seam now compile-checked

- Context: Step 7 required backend-agnostic control interfaces with usage examples.
- Learning: A single `ControlBackend` contract with typed value objects is enough to keep relay/runtime decoupled before adapter details are finalized.
- Action taken: Added `interfaces.go` and compile-checked usage example in `example_usage_test.go`; updated control-backend README and marked step 7 complete.
- Needs cross-track share: yes
- Follow-up: Step 17 can refine semantics and expand method contracts without breaking package discovery.

## 2026-02-26 - Versioned schema placeholders unblock contract work

- Context: Step 6 required protocol package discoverability with explicit versioning and schema placeholders.
- Learning: Creating a versioned schema folder early (`schemas/v0alpha1`) gives downstream tracks a stable target for contract iteration.
- Action taken: Added protocol `version.json`, `versioning.md`, and placeholder schemas for open/data/close/renew/error/version-negotiation; marked step 6 complete.
- Needs cross-track share: yes
- Follow-up: Step 15 should replace placeholder fields with finalized wire contract definitions.

## 2026-02-26 - Web workspace baseline and root scripts

- Context: Step 5 required Next.js TypeScript initialization with root-level lint/typecheck/test access.
- Learning: Root npm workspaces scripts keep web checks discoverable for CI while isolating web dependencies under `apps/web`.
- Action taken: Added Next.js app scaffold, TypeScript/lint/test configs, and root scripts for `build`, `lint`, `typecheck`, and `test`; marked step 5 complete.
- Needs cross-track share: yes
- Follow-up: CI should call root scripts to keep web checks consistent across tracks.

## 2026-02-26 - Blocker: Node.js runtime missing for web workspace step

- Context: Step 5 requires initializing and validating a Next.js TypeScript workspace.
- Learning: This environment currently lacks `node`/`npm`, so web bootstrap/lint/typecheck/test scripts cannot be executed.
- Action taken: Verified runtime availability with `node --version && npm --version`; command failed with `node: command not found`.
- Needs cross-track share: no
- Follow-up: Install Node.js (and npm) in this worktree environment, then continue with step 5.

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
