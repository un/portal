# L4 Tunnel On-Call Runbook

Use this runbook with `l4-tunnel-slo` dashboard and `l4-tunnel-slo` alert rules.

## Alert: First-connect latency p95 high

1. Check `First-connect latency (p95)` and `Reconnect churn` panels for the same interval.
2. If reconnect churn is high, inspect recent deploys for reconnect/backoff changes.
3. Validate control-plane health and relay saturation before rollback.
4. If p95 remains >2.0s for 15 minutes, trigger rollback to the previous stable release.

## Alert: Stream error ratio high

1. Confirm `relay_error_total` increase against `relay_open_total` baseline.
2. Break down by tenant hash and region to isolate blast radius.
3. Check policy deny panel to separate authorization errors from transport errors.
4. If errors are transport-related and rising, disable canary and roll back.

## Alert: Reconnect churn spike

1. Inspect reconnect reason labels (`network`, `subscription`, `auth_refresh`, `unknown`).
2. Compare churn to session transitions (`ERROR_BACKOFF -> CONNECTING`).
3. If a single region is hot, shift traffic away before global rollback.
4. If global and sustained, revert latest runtime/reconnect config change.

## Alert: Policy deny spike

1. Verify if deny spike aligns with intentional policy rollout window.
2. Inspect deny reason labels to detect unexpected `route_tenant_mismatch` growth.
3. If deny reasons are unexpected, pause policy automation and restore prior policy snapshot.

## Alert: Auth/session failure spike

1. Check auth failure panel (`tunnel_auth_fail_total`) by `component` and `reason`.
2. Correlate failures with auth provider deployment or key/token rotation windows.
3. If failures include unexpected tenant scope mismatches, pause rollout and validate middleware/session scope policy.
4. If failures are global and sustained, execute `infra/ops/readiness/auth-provider-rollback-plan.md` before broad canary promotion.
5. Follow `infra/ops/readiness/auth-enroll-incident-playbook.md` for full auth/enroll triage and recovery steps.

## Alert: Subscription lag p95 high

1. Compare lag panel with reconnect churn and control-backend readiness probes.
2. Verify replay cursor progression and subscription reconnect outcomes.
3. If lag continues to grow, reduce rollout traffic and prioritize control-plane recovery.

## Alert: Drain event storm

1. Break down drain source labels (`token.revoke`, `policy.change`, `drain.signal`, `manual`).
2. Validate whether drain storm aligns with planned revoke/policy actions.
3. If unplanned, pause automation and evaluate abuse/misconfiguration before continuing rollout.

## Alert: Diagnostics export failures

1. Confirm failure ratio in diagnostics panels (`agent_diagnostics_bundle_total`).
2. Run local probe `agent diagnostics --format json` on affected runtime host.
3. If failures persist, escalate to runtime owner; incident evidence collection may be incomplete until repaired.

## Escalation and evidence

- Attach dashboard screenshots and alert history to incident timeline.
- Include last known good perf harness report from `.tmp/perf-harness/` artifact in incident notes.
- Capture rollback decision point and post-rollback metric recovery window.
