# Auth and Enrollment Incident Playbook

Use this playbook for login exchange failures, refresh loops, and enrollment token issues in productionized runtime/relay/web paths.

## Severity guide

- `SEV-1`: >30% operators blocked from login/enroll, or active customer outage tied to auth provider/control-plane auth.
- `SEV-2`: localized tenant impact, degraded but recoverable with retry.
- `SEV-3`: single-user or non-prod issue.

## Symptom-to-action map

| Symptom | Likely signal | Immediate action | Owner |
| --- | --- | --- | --- |
| Web login returns `AUTH_INVALID_TOKEN` spike | `L4TunnelAuthFailureSpike` alert, web `/api/web/*` 401/403 growth | Validate auth provider health, check client secret rotation timestamp, run runtime/relay `/readyz` probes | on-call + web/runtime owners |
| CLI refresh loop (`AUTH_EXPIRED_TOKEN` -> retry -> fail) | Runtime readiness probe fails, auth fail counter increase | Clear stale session (`agent login` re-auth), verify issuer and token audience config, pause canary promotion | runtime owner |
| Enrollment token rejected unexpectedly | enroll command errors and revoke/policy events normal | Verify token one-time status, regenerate bootstrap token from trusted operator path, audit for replay attempts | platform + security |
| Enrollment succeeds but runtime cannot start | `agent probe --type readiness` fails on control-backend check | Verify control backend endpoint/token, run relay `/readyz`, check control-plane outage lane | runtime + control-plane owners |

## Triage procedure

1. Capture scope (tenant(s), env, first failure timestamp, auth/enroll endpoint).
2. Run probes:
   - `curl -fsS "${RELAY_READY_URL}/readyz"`
   - `go run ./apps/agent-cli probe --type readiness`
3. Confirm whether failures are auth-provider, token-state, or control-plane availability.
4. If auth-provider related and sustained >10m, execute rollback plan (`infra/ops/readiness/auth-provider-rollback-plan.md`).

## Recovery actions

- Re-auth users with expired/revoked sessions.
- Regenerate enrollment bootstrap tokens for affected nodes.
- Pause automated policy/revoke jobs if deny or drain storms are unplanned.
- Re-run readiness and targeted smoke checks after mitigation:
  - `go test ./apps/agent-cli/cmd -run 'TestProbeReadinessPassesWithHealthyDeps'`
  - `go test ./apps/relay/internal/relay -run 'TestServiceReadyzReportsBackendOutage'`

## Rollback actions

1. Freeze canary progression.
2. Restore previous auth provider credentials/config bundle.
3. Redeploy last known good runtime/relay/web build.
4. Validate probes and auth failure alerts recover.
5. Document rollback trigger and evidence.

## Escalation criteria

- Escalate to security immediately if token leakage is suspected.
- Escalate to platform lead when outage persists >15 minutes after rollback.
- Escalate to incident commander for any `SEV-1` customer impact.
