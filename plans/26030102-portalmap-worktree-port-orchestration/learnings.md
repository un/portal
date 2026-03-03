# Portalmap Worktree Port Orchestration Learnings

Use this shared file for learnings that impact more than one track.

- Prepend new entries at the top.
- Keep entries concise and actionable.
- Include concrete file paths, commands, and evidence links when possible.

Template:

## 2026-03-03 - Root-invoked explicit suffix flows need service inference to avoid synthetic collisions

- Agent/Track: testing-release
- Context: M8 step 69 validation added a deterministic adoption test for app-invoked and root-invoked wrappers; root invocation from repo root with `-s` initially failed because current service resolved as root package and collided with real app suffixes.
- Learning: when invocation source is CLI suffix and cwd resolves to repo-root package, infer current service package from unique suffix match across root config/workspace package metadata before building the service map.
- Action taken: updated root invocation inference in `apps/portalmap/internal/cli/run_wrapper.go`, added deterministic adoption coverage in `apps/portalmap/internal/cli/adoption_flow_test.go`, and validated with `go test ./internal/cli -run TestMonorepoAdoptionRootAndAppInvocationDeterministicPorts -v`.
- Follow-up: if multiple services intentionally share a suffix in root scripts, require explicit disambiguation mechanism rather than heuristic inference.

## 2026-03-03 - Surface env/suffix contract diagnostics outside runtime launch paths

- Agent/Track: testing-release
- Context: M7 hardening needed closure on M6 follow-ups where suffix-map and env-collision diagnostics only appeared during `run` failures.
- Learning: build a reusable contract diagnostics payload (`service_contract`) and emit it from both `status --json` and `doctor --json`; this prevents blind spots during triage and allows CI checks without starting app processes.
- Action taken: implemented contract diagnostics in `apps/portalmap/internal/cli/service_contract.go`, expanded command outputs in `apps/portalmap/internal/cli/status.go` and `apps/portalmap/internal/cli/doctor.go`, added workspace advanced-syntax diagnostics in `apps/portalmap/internal/config/workspace_graph.go`, and validated with `apps/portalmap/internal/cli/ops_diagnostics_test.go`.
- Follow-up: M8 should publish examples mapping `doctor` check IDs to remediation playbooks in operations docs.

## 2026-03-02 - Handoff validation should bundle command evidence and scope proof

- Agent/Track: env-integration
- Context: M6 finalization required exact validation command evidence and explicit changed-path compliance before integrator cherry-pick.
- Learning: capture required command outputs as reproducible artifacts (`/tmp/portalmap_m6_validation.json`, `/tmp/portalmap_m6_env_smoke.json`) and pair them with `origin/main...HEAD` file-scope verification so integrators can audit both behavior and repository-boundary adherence quickly.
- Action taken: reran `go test ./...`, `go test -race ./...`, targeted env tests, run-wrapper env smoke, steps JSON validation, and git diff/log checks; updated `plans/26030102-portalmap-worktree-port-orchestration/m6-integration-handoff.md` with concrete evidence and path-scope statement.
- Follow-up: M7 handoffs should keep the same artifact-first pattern and include failure-path diagnostics for doctor/status/gc outputs.

## 2026-03-02 - Env injection must resolve a repository-wide service suffix contract before child launch

- Agent/Track: env-integration
- Context: M6 introduced sibling `PORT_*`, optional `URL_*`, and `PORTALMAP_SERVICES_JSON` injection for monorepo service discovery.
- Learning: compute a single service suffix map before process launch (CLI/app/root precedence, duplicate suffix rejection, missing suffix diagnostics) and run env-token collision checks against that full map; this keeps runtime env and JSON blob consistent and fails safely with `ENV_NAME_COLLISION` before the child process starts.
- Action taken: added workspace graph + suffix map resolvers in `apps/portalmap/internal/config/workspace_graph.go` and `apps/portalmap/internal/config/service_suffix_map.go`, payload builder in `apps/portalmap/internal/envmap/payload.go`, and run wrapper integration/error mapping in `apps/portalmap/internal/cli/run_wrapper.go`.
- Follow-up: M7 should surface the same map diagnostics in `doctor`/`status` output so operators can detect missing suffixes and env collisions without running a wrapped process.

## 2026-03-02 - Run wrapper must own lease lifecycle across retries and signals

- Agent/Track: cli-runtime
- Context: M4 closed M3 residual risks by wiring allocator lifecycle into `portalmap run` with bind-failure retries and signal forwarding.
- Learning: treat each child launch attempt as a full lease lifecycle (`StartLease` -> heartbeat loop -> `StopLease`) and always stop the active lease before retrying or returning; this prevents leaked active leases and keeps cooldown reclaim deterministic.
- Action taken: implemented runtime orchestration in `apps/portalmap/internal/cli/run_wrapper.go`, added repo/package/suffix discovery hardening in `apps/portalmap/internal/config/*.go`, and validated invariants with integration tests in `apps/portalmap/internal/cli/run_integration_test.go`.
- Follow-up: M5 should continue using stable CLI code mapping (`SUFFIX_UNRESOLVED`, `SUFFIX_COLLISION`, `STATE_LOCK_TIMEOUT`, `STATE_CORRUPT`, `PREFIX_POOL_EXHAUSTED`, `CHILD_BIND_FAILED`) for nav-related command paths.

## 2026-03-02 - Lease lifecycle relies on writer-driven cleanup with injected clock

- Agent/Track: allocator-leases
- Context: M3 introduced real prefix allocation, cooldown reclaim/expiry, and stale lease transitions on top of M2 lock-safe mutation APIs.
- Learning: keep cleanup colocated with every allocator writer mutation (`StartLease`, `Heartbeat`, `StopLease`) and inject both clock and PID liveness so deterministic tests can validate 5-minute cooldown and 30-second stale expiry without sleeps.
- Action taken: added allocator manager and typed errors in `apps/portalmap/internal/allocator/*.go` plus invariant tests in `apps/portalmap/internal/allocator/manager_test.go`; validated with `go test ./...` and targeted allocator runs from `apps/portalmap`.
- Follow-up: M4 runtime wrapper should schedule heartbeat ticks at `HeartbeatInterval` and always execute `StopLease` on shutdown paths.

## 2026-03-02 - Stale-lock stealing must not treat fresh parse errors as stale

- Agent/Track: state-locking
- Context: M2 concurrency tests exposed lock corruption risk under high contention when metadata parsing races with lock-file creation.
- Learning: stale-lock steal logic must age-gate unreadable metadata (`mtime >= stale threshold`) before removal; otherwise a live writer can be preempted and atomic-write guarantees collapse.
- Action taken: updated stale-lock logic in `apps/portalmap/internal/state/lock.go`, added contention regressions in `apps/portalmap/internal/state/store_test.go`, and verified with `go test ./...` plus `go test -race ./...` from `apps/portalmap`.
- Follow-up: M3 and M4 should call the shared lock helper directly and avoid custom stale-lock parsing.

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
