# Local Learnings: agent-cli-runtime

Track scope: real auth and enrollment providers, command completion, runtime bootstrap, and reconnect drain behavior.

Prepend new entries at the top.

## 2026-02-28 - M3 handoff audit confirms integration package boundaries

- Context: Final Milestone M3 handoff audit for steps 22-34.
- Learning: M3 stays integration-safe when scope is constrained to `apps/agent-cli` auth/enroll/command paths and validation always includes both deterministic package tests and the live-gated integration skip path.
- Action taken: Re-ran focused auth/enroll/cmd tests, integration/redaction checks, and step-toggle audit (`22-34` only) before publishing `m3-handoff.md`.
- Needs cross-track share: yes
- Follow-up: M4/M5/M6 should keep startup preflight/status wiring on shared control-backend config and expand live-gated coverage without weakening safe-skip behavior.

## 2026-02-28 - M3 CLI flows now enforce preflight and schema contracts

- Context: Completed M3 steps 22-34 for auth/enroll provider cutover, startup preflight, status/diagnostics output contracts, and command integration coverage.
- Learning: Using one mode-driven wiring path (`runtime.LoadConfig` + `runtime.NewBackend`) plus explicit command-level preflight checks keeps mock/dev usable while making live mode behavior deterministic for automation and operator triage.
- Action taken: Replaced demo providers with explicit mock/live providers, added session migration and proactive refresh logic, implemented status/diagnostics schema outputs with default secret hashing, standardized exit-code mapping, and added env-gated CLI integration tests.
- Needs cross-track share: yes
- Follow-up: M4 runtime bootstrap/drain work should reuse `collectStatus`/preflight semantics and preserve the same live test gate contract (`LIVE_BACKEND_E2E` + `LIVE_CONTROL_BACKEND_*`).

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
