# Local Learnings: env-integration

Track scope: env var naming, sibling service mapping, monorepo package discovery, and adoption ergonomics.
Code-write scope: only `apps/portalmap/**`, optional `packages/portalmap-npm/**`, and this plan folder.

Prepend new entries at the top.

## 2026-03-02 - Final handoff needs executable env smoke evidence

- Context: M6 handoff had to prove injected env behavior, sibling URL/port vars, and `PORTALMAP_SERVICES_JSON` contract with exact validation command output.
- Learning: a temporary git repo plus built `portalmap` binary gives deterministic smoke evidence for real wrapper execution (`PORT`, `PORT_<SAFE>`, `URL_<SAFE>`, JSON blob) without mutating tracked fixtures.
- Action taken: ran and captured smoke output to `/tmp/portalmap_m6_env_smoke.json`, plus full validation run output in `/tmp/portalmap_m6_validation.json`, and linked those artifacts in `plans/26030102-portalmap-worktree-port-orchestration/m6-integration-handoff.md`.
- Needs cross-track share: yes
- Follow-up: M7 hardening should add failure-path env smoke variants (collisions, missing suffixes, disabled URL/JSON toggles).

## 2026-03-02 - Build sibling envs from service-intent packages

- Context: M6 needed workspace graph discovery plus deterministic sibling env injection without forcing every workspace package to become a runtime service.
- Learning: treat the sibling service set as union of current package, root `services` entries, and workspace packages that explicitly declare `portalmap.suffix`; this keeps non-service libraries out of required suffix diagnostics while still enforcing duplicate/missing/collision safety for real services.
- Action taken: implemented workspace discovery and suffix-map resolution in `apps/portalmap/internal/config/workspace_graph.go` and `apps/portalmap/internal/config/service_suffix_map.go`, wired run-time env payload generation in `apps/portalmap/internal/envmap/payload.go` and `apps/portalmap/internal/cli/run_wrapper.go`, and validated with new integration tests.
- Needs cross-track share: yes
- Follow-up: M7 doctor/status should reuse `BuildServiceSuffixMap` + env normalization to report missing suffixes and `ENV_NAME_COLLISION` before runtime.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
