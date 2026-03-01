# Auth Provider Rollback Plan

Use this plan when auth-provider cutover causes sustained login/session failures.

## Rollback objectives

1. Restore successful login/session validation without service interruption.
2. Preserve session safety (no token leakage, no cross-tenant scope bypass).
3. Keep rollback actions scriptable and repeatable.

## Rollback toggles and inputs

- `AUTH_ISSUER_URL`
- `AUTH_CLIENT_ID`
- `AUTH_CLIENT_SECRET`
- `CONTROL_BACKEND_ENDPOINT`
- `CONTROL_BACKEND_MODE` / `CONTROL_BACKEND_TOKEN` (if control-plane auth mode changed during cutover)

Rollback uses previous known-good secret/config versions for the variables above.

## Preconditions

- Auth failure alert is active (`L4TunnelAuthFailureSpike`) for at least 10 minutes.
- Incident commander approves rollback.
- Last known good auth config version is identified.

## Execution procedure

1. Freeze canary promotion.
2. Restore previous auth provider secret/config versions.
3. Redeploy web/runtime/relay services with restored auth config.
4. Run rollback preflight script:
   - `AUTH_ROLLBACK_ENABLED=1 bash scripts/auth-provider-rollback-check.sh`
5. Verify probes and dashboards recover:
   - relay `/readyz`
   - `agent probe --type readiness`
   - auth failure panel returns to baseline.

## Session safety rules during rollback

- Do not bypass token validation in runtime/relay/web paths.
- Keep redaction enabled for all diagnostics/log output.
- Force re-auth for stale/invalid sessions after rollback if identity mismatch is detected.

## Validation checklist

- [ ] Auth failure alert clears or trends toward baseline.
- [ ] No new cross-tenant deny regressions.
- [ ] Enrollment flow succeeds with fresh bootstrap token.
- [ ] Readiness probes pass for relay/runtime.

## Abort criteria

- Rollback does not reduce auth failures within 15 minutes.
- Unexpected policy deny or drain storms begin during rollback.
- Security concern indicates potential credential compromise.

Escalate immediately to security + platform leads if abort criteria trigger.
