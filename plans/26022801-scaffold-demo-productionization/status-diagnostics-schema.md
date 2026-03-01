# M1 Step 7 - Status and Diagnostics Schema Contract

Date locked: 2026-02-28
Schema family: `agent.status.v1`, `agent.diagnostics.v1`

This document freezes machine-readable and human-readable output contracts for `agent status` and `agent diagnostics`.

## Output Modes

- `human` (default): concise operator-focused summary for terminal use.
- `json`: stable machine-readable payload for automation.

Both commands must support `--format human|json`.

## `agent status` JSON Contract

### Top-level shape (`agent.status.v1`)

```json
{
  "schema_version": "agent.status.v1",
  "generated_at": "2026-02-28T20:00:00Z",
  "overall": "ok",
  "auth": {
    "state": "active",
    "subject": "user_01",
    "org_id": "org_01",
    "access_expires_at": "2026-02-28T20:15:00Z",
    "refresh_expires_at": "2026-03-30T20:00:00Z"
  },
  "enrollment": {
    "state": "active",
    "node_id": "node_server_01",
    "network_id": "net_01"
  },
  "control_backend": {
    "mode": "live",
    "endpoint": "https://control.example",
    "last_health": "ok",
    "latency_ms": 34
  },
  "runtime": {
    "mode": "client",
    "connection_state": "ACTIVE",
    "reconnect": {
      "attempts_total": 2,
      "last_reason": "network",
      "last_attempt_at": "2026-02-28T19:59:55Z"
    },
    "streams": {
      "active": 3,
      "draining": 0
    }
  },
  "mappings": {
    "total": 5,
    "active_ports": 4,
    "conflicts": 0
  },
  "checks": [
    {
      "name": "auth-session",
      "status": "ok",
      "message": "session valid"
    }
  ]
}
```

### Field constraints

- `overall`: one of `ok`, `degraded`, `error`.
- `runtime.connection_state`: one of values from `controlbackend.ConnectionState`.
- `checks[].status`: one of `ok`, `warn`, `fail`.
- Unknown additive fields are allowed; removing or renaming existing fields requires `v2`.

## `agent diagnostics` JSON Contract

### Top-level shape (`agent.diagnostics.v1`)

```json
{
  "schema_version": "agent.diagnostics.v1",
  "generated_at": "2026-02-28T20:00:00Z",
  "bundle_id": "diag_01H...",
  "status_snapshot": {"schema_version": "agent.status.v1"},
  "config": {
    "agent_mode": "client",
    "control_backend_mode": "live",
    "relay_url": "wss://relay.example",
    "fingerprints": {
      "control_backend_token": "sha256:8ec9...",
      "access_token": "sha256:4d1a..."
    }
  },
  "runtime_counters": {
    "reconnect_attempt_total": 2,
    "policy_deny_total": 0,
    "stream_open_total": 12,
    "stream_error_total": 1
  },
  "recent_events": [
    {
      "ts": "2026-02-28T19:59:55Z",
      "component": "runtime",
      "event": "reconnect.attempt",
      "level": "info",
      "fields": {"reason": "network"}
    }
  ],
  "redactions": [
    {
      "field": "config.control_backend_token",
      "policy": "hash_only"
    }
  ]
}
```

Diagnostics may additionally be exported as an archive, but archive manifest must contain the JSON above as `diagnostics.json`.

## Human Output Contract

### `agent status` (human)

Required sections in order:

1. `Overall` (`OK`/`DEGRADED`/`ERROR`)
2. `Auth` (subject, org, expiry summary)
3. `Enrollment` (node/network state)
4. `Control Backend` (mode, endpoint, health latency)
5. `Runtime` (connection state, streams, reconnect posture)
6. `Checks` (failing/warning checks first)

### `agent diagnostics` (human)

Required sections in order:

1. `Bundle` (bundle id, timestamp, output location)
2. `Status Snapshot`
3. `Config Fingerprints` (never raw secrets)
4. `Runtime Counters`
5. `Recent Events`
6. `Redaction Summary`

## Redaction Policy

| Field class | Default output | Notes |
| --- | --- | --- |
| Access/refresh/bootstrap/control tokens | hash fingerprint and/or `<redacted>` marker only | Never print plaintext in human or JSON output. |
| Session IDs | partial (`sess_abcd...`) | Sufficient for correlating logs without full disclosure. |
| User subject/email | allowed in status/diagnostics | Considered operator-visible identity metadata. |
| Endpoint URLs | allowed | Query strings containing credentials must be stripped. |

Redaction behavior is mandatory. If `--unsafe-no-redact` is supplied, output remains redacted and includes a warning event for auditability.

## Triage Use-Case Requirements

Schema must support these operator questions without additional logs:

1. Is auth valid or revoked/expired?
2. Is backend reachable and how latent is it?
3. Is runtime in `ACTIVE`, `DRAINING`, or reconnect backoff?
4. Are stream/mapping counts healthy?
5. Were secrets protected in emitted diagnostics?

## Compatibility and Testing

- Golden tests must pin complete JSON payloads for representative states.
- Any breaking output change requires schema version bump and migration note.
- CI compatibility tests (M8 step 83) must fail on unversioned field changes.

Compatibility gate command:

- `go test ./apps/agent-cli/cmd -run 'TestStatusDiagnosticsGoldenOutputs|TestStatusJSONCompatibilityRequiredPaths|TestDiagnosticsJSONCompatibilityRequiredPaths' -count=1`

Versioning strategy:

1. `v1` remains additive-only for machine-readable output (new fields allowed, removed/renamed fields are not).
2. If any existing JSON field is removed, renamed, or semantic type-changed, bump schema to `v2` for the affected command.
3. Any schema bump requires operator migration notes and explicit automation impact callouts in release sign-off.
