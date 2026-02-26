# Relay Data Plane Learnings

Track scope: relay auth/session, routing, stream lifecycle, limits, and observability.

Prepend new entries at the top.

## 2026-02-26 - Step 25 relay lifecycle scaffold

- Context: Step 25 required a runnable relay entrypoint with lifecycle hooks and graceful shutdown.
- Learning: Keeping relay and metrics listeners explicit in the service object makes startup and shutdown deterministic for tests and later scheduler wiring.
- Action taken: Added validated config loading, service start/stop hooks, signal-aware main entrypoint, and lifecycle tests.
- Needs cross-track share: no
- Follow-up: Reuse this service shell for auth/session/stream managers in subsequent steps.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
