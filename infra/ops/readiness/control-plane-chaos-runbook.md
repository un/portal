# Control-Plane Outage Chaos Runbook

Use this runbook to validate that runtime, relay, and web surfaces degrade safely during control-plane outage conditions and recover deterministically when dependencies return.

## Goal

- Prove outage handling does not fall back to demo/in-memory production paths.
- Prove readiness surfaces expose dependency failures quickly.
- Prove retry/reconnect paths recover without duplicate or unsafe behavior.

## Deterministic local failure-injection lane

Run all deterministic outage checks:

```bash
bash scripts/control-plane-chaos-tests.sh
```

This wrapper executes:

- Runtime outage and reconnect checks in `apps/agent-cli/internal/runtime/client_test.go`.
- Relay readiness degradation check in `apps/relay/internal/relay/service_test.go`.
- Web outage/recovery boundary test in `apps/web/src/lib/web-surface-client.test.ts` (safe `SKIP` if web dependencies are not installed).

## Expected outcomes

- Runtime fails closed on hard control-plane outage and does not apply fallback mappings.
- Runtime reconnect test verifies deterministic recovery after transient subscription failures.
- Relay `/readyz` flips to `503` during control-backend outage and redacts sensitive error text.
- Web client returns typed failure during outage and succeeds on subsequent healthy response without synthetic fallback data.

## Live lane (optional)

For an environment with live backend credentials configured:

```bash
LIVE_BACKEND_E2E=1 bash scripts/control-backend-live-tests.sh
LIVE_BACKEND_E2E=1 bash scripts/web-live-smoke-tests.sh
```

Live commands are env-gated and return explicit `SKIP` output when required variables are absent.
