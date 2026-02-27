# L4 Tunnel SLO Dashboard

Primary board name: `l4-tunnel-slo`.

## Row 1: Latency SLOs

1. **First-connect latency (p50/p95/p99)**
   - Query:
   - `histogram_quantile(0.95, sum(rate(tunnel_first_connect_latency_seconds_bucket[10m])) by (le))`
   - Threshold: `p95 < 1.8s` (guardrail below 2.0s SLO).

2. **Warm-idle reuse latency (p95)**
   - Query:
   - `histogram_quantile(0.95, sum(rate(tunnel_warm_reuse_latency_seconds_bucket[10m])) by (le))`
   - Threshold: `p95 < 0.2s`.

3. **Relay open latency (p95)**
   - Query:
   - `histogram_quantile(0.95, sum(rate(relay_open_latency_seconds_bucket[10m])) by (le))`

## Row 2: Reliability

1. **Stream error ratio**
   - Query:
   - `sum(rate(relay_error_total[5m])) / clamp_min(sum(rate(relay_open_total[5m])), 1)`
   - Target: `< 2%` sustained.

2. **Policy deny rate**
   - Query:
   - `sum by (reason) (rate(tunnel_policy_deny_total[5m]))`
   - Use to distinguish expected denies from regressions.

3. **Reconnect churn**
   - Query:
   - `sum(rate(tunnel_reconnect_attempt_total[5m])) by (reason, outcome)`
   - Watch for bursty retry patterns after deploys.

## Row 3: Session health

1. **State transition heatmap**
   - Query:
   - `sum(rate(tunnel_session_state_transitions_total[5m])) by (from_state, to_state)`

2. **Warm-idle reuse ratio**
   - Query:
   - `sum(rate(tunnel_session_state_transitions_total{from_state="WARM_IDLE",to_state="ACTIVE"}[10m])) / clamp_min(sum(rate(tunnel_session_state_transitions_total{to_state="ACTIVE"}[10m])), 1)`

3. **Open vs close balance**
   - Query:
   - `sum(rate(relay_open_total[5m])) - sum(rate(relay_close_total[5m]))`
   - Non-zero drift may indicate leaked streams.

## Operational filters

- Environment: `production`, `preview`.
- Region/cluster.
- Tenant hash.
- Node role (`client`, `server`, `relay`).

See `infra/ops/observability/runbook.md` for alert-driven triage.
