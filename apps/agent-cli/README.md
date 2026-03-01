# Agent CLI App

Go CLI for local client mode and remote server mode.

## Commands

- `agent login --auth-code <code>`
- `agent enroll --bootstrap-token <token>`
- `agent run-client [--dry-run]`
- `agent run-server [--dry-run]`
- `agent status [--format human|json]`
- `agent diagnostics [--format human|json] [--output <path>] [--unsafe-no-redact]`

## Runtime behavior

- Auth and enroll providers are selected by `CONTROL_BACKEND_MODE` (`mock` or `live`).
- Live mode calls `/v1/auth/*` and `/v1/enrollment/exchange` endpoints.
- Startup preflight for `run-client` and `run-server` validates persisted state plus control backend health before entering the run loop.
- Session persistence uses `agent/session` and automatically migrates legacy `agent/session-token`, `agent/session-demo`, and `AGENT_SESSION_TOKEN` inputs.

## Status and diagnostics

- `status` emits schema `agent.status.v1`.
- `diagnostics` emits schema `agent.diagnostics.v1`.
- Default diagnostics behavior hashes sensitive token values (`sha256:*`) and never prints plaintext tokens.

## Exit codes

- `0` success
- `1` generic failure
- `2` usage error
- `3` auth required
- `4` conflict
- `5` unavailable
- `6` preflight failed
