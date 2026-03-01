# Runtime and Relay Probe Runbook

Use these checks to verify process liveness and dependency readiness after deploys or during incident triage.

## Relay probes

- Liveness: `GET /livez` (or legacy `GET /healthz`) returns `200 ok` when process is serving.
- Readiness: `GET /readyz` returns `200 ok` only when:
  - relay background loops are running, and
  - control-backend health probe succeeds (or mock mode is explicitly active without token).

Examples:

```bash
curl -fsS "http://127.0.0.1:9443/livez"
curl -fsS "http://127.0.0.1:9443/readyz"
```

## Runtime probes (`agent-cli`)

- Liveness: `agent probe --type liveness`.
- Readiness: `agent probe --type readiness` (uses status dependency checks; exits non-zero when any check is `fail`).

Examples:

```bash
go run ./apps/agent-cli probe --type liveness
go run ./apps/agent-cli probe --type readiness
```

## Env-gated combined probe wrapper

`bash scripts/readiness-probes.sh`

- `RELAY_READY_URL`: base relay URL (for example `http://127.0.0.1:9443`).
- `RUNTIME_PROBE_ENABLED=1`: enables runtime probe execution.

When env vars are absent, the script exits safely with explicit `SKIP` output.
