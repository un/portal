# M3 Handoff - CLI auth/enroll/command productionization (steps 22-34)

Date: 2026-02-28
Branch: `opencode/calm-canyon`
Milestone: `M3`

## Completed scope (steps 22-34)

- Scope audit: `steps.json` serials `22-34` are `completed=true`.
- Scope safety: step toggle diff against `HEAD` confirms only serials `22-34` changed; no toggles outside milestone range.

## Objective-by-objective quality audit

- Step 22: provider boundaries split by mode using explicit mock/live implementations in `apps/agent-cli/internal/auth/provider.go` and `apps/agent-cli/internal/enroll/provider.go`, with config-driven wiring in `apps/agent-cli/cmd/root.go`.
- Step 23: real login start flow implemented in `apps/agent-cli/internal/auth/provider.go` (`/v1/auth/login/start`) with pending state + expiry tracking and state enforcement before exchange.
- Step 24: code exchange path implemented in `apps/agent-cli/internal/auth/provider.go` (`/v1/auth/login/exchange`) with deterministic HTTP/error-envelope -> backend code mapping (`backendErrorFromResponse`).
- Step 25: refresh path implemented in `apps/agent-cli/internal/auth/session.go` (`EnsureRefreshedSession`) and consumed by runtime startup in `apps/agent-cli/cmd/run_client.go`.
- Step 26: session migration implemented in `apps/agent-cli/internal/auth/session.go` from `agent/session-token`, `agent/session-demo`, and `AGENT_SESSION_TOKEN`; migration path is safe and repeatable.
- Step 27: real enrollment exchange implemented in `apps/agent-cli/internal/enroll/provider.go` (`/v1/enrollment/exchange`) with node metadata and typed error mapping.
- Step 28: rerun enrollment semantics are explicit in `apps/agent-cli/cmd/enroll.go` and covered in `apps/agent-cli/cmd/enroll_test.go` (idempotent success on matching identity, conflict on mismatch).
- Step 29: run-client preflight implemented in `apps/agent-cli/cmd/run_client.go` (session load, proactive refresh, session validate, backend health probe).
- Step 30: run-server preflight implemented in `apps/agent-cli/cmd/run_server.go` (identity load/shape validation + backend health probe).
- Step 31: status command implemented in `apps/agent-cli/cmd/status.go` with `--format human|json`, schema `agent.status.v1`, and tests in `apps/agent-cli/cmd/status_diagnostics_test.go`.
- Step 32: diagnostics command implemented in `apps/agent-cli/cmd/diagnostics.go` with token fingerprint redaction by default and `--unsafe-no-redact` override; redaction test coverage in `apps/agent-cli/cmd/status_diagnostics_test.go`.
- Step 33: command UX and exit codes standardized in `apps/agent-cli/cmd/errors.go`, `apps/agent-cli/cmd/root.go`, `apps/agent-cli/cmd/exit_codes_test.go`, and operator docs in `apps/agent-cli/README.md`.
- Step 34: CLI integration suite added in `apps/agent-cli/cmd/integration_test.go` for mock full command path and env-gated live lane with safe skip behavior.

## Files changed

### Code

- `apps/agent-cli/cmd/root.go`
- `apps/agent-cli/cmd/login.go`
- `apps/agent-cli/cmd/enroll.go`
- `apps/agent-cli/cmd/run_client.go`
- `apps/agent-cli/cmd/run_server.go`
- `apps/agent-cli/cmd/status.go`
- `apps/agent-cli/cmd/diagnostics.go`
- `apps/agent-cli/cmd/errors.go`
- `apps/agent-cli/internal/auth/provider.go`
- `apps/agent-cli/internal/auth/session.go`
- `apps/agent-cli/internal/enroll/provider.go`

### Tests

- `apps/agent-cli/cmd/root_test.go`
- `apps/agent-cli/cmd/login_test.go`
- `apps/agent-cli/cmd/enroll_test.go`
- `apps/agent-cli/cmd/run_client_test.go`
- `apps/agent-cli/cmd/run_server_test.go`
- `apps/agent-cli/cmd/status_diagnostics_test.go`
- `apps/agent-cli/cmd/exit_codes_test.go`
- `apps/agent-cli/cmd/integration_test.go`
- `apps/agent-cli/internal/auth/provider_test.go`
- `apps/agent-cli/internal/auth/session_test.go`
- `apps/agent-cli/internal/enroll/provider_test.go`

### Docs and plan metadata

- `apps/agent-cli/README.md`
- `plans/26022801-scaffold-demo-productionization/steps.json`
- `plans/26022801-scaffold-demo-productionization/m3-handoff.md`
- `plans/26022801-scaffold-demo-productionization/agents/agent-cli-runtime/learnings.md`
- `plans/26022801-scaffold-demo-productionization/learnings.md`

### Scripts

- None

## Validation commands and outcomes

- `python3 -m json.tool plans/26022801-scaffold-demo-productionization/steps.json >/dev/null` -> PASS
- `python3` step-toggle audit script against `HEAD` (`22-34` complete, no toggles outside range) -> PASS
- `go test ./apps/agent-cli/internal/auth ./apps/agent-cli/internal/enroll ./apps/agent-cli/cmd` -> PASS
- `go test ./apps/agent-cli/cmd -run 'TestCLIIntegrationMockFlow|TestCLIIntegrationLiveModeEnvGated' -v` -> PASS (`TestCLIIntegrationLiveModeEnvGated` SKIP-safe without env)
- `go test ./apps/agent-cli/cmd -run 'TestStatusJSONSchema|TestDiagnosticsJSONRedactsSecretsByDefault' -v` -> PASS
- `git status --short` post-validation -> PASS (no unrelated generated artifacts introduced)

## Env required for live checks

- `LIVE_BACKEND_E2E=1`
- `LIVE_CONTROL_BACKEND_ENDPOINT`
- `LIVE_CONTROL_BACKEND_TOKEN`

## Key design decisions

- Mode-driven wiring in `cmd.DefaultDeps` selects mock/live auth and enroll providers from one backend runtime config source (`runtime.LoadConfig` + `runtime.NewBackend`).
- Auth provider uses explicit state tracking for login initiation and deterministic backend error mapping for exchange/refresh/validate.
- Session model now stores issue/expiry metadata and supports proactive refresh before runtime start.
- Startup preflight is command-local (`run-client`, `run-server`) and validates persisted prerequisites plus backend health before entering loops.
- Status/diagnostics outputs are schema-versioned and default to secret-safe output with fingerprint-based redaction.

## Risks and open items (M4/M5/M6)

- M4 should keep using the existing command preflight + status collection surfaces to avoid duplicate health semantics once runtime bootstrap/drain wiring lands.
- M5/M6 automation dependencies on `agent.status.v1` and `agent.diagnostics.v1` should treat fields as additive-only unless schema version is bumped.
- Live-gated integration lane currently validates command contract and safe-skip behavior; downstream milestones should expand live flow breadth while preserving env-gated safety.

## Ready for integration

ready for integration: yes
