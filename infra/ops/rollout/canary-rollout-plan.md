# Canary Rollout Plan (M8/S82)

Release type: runtime/relay performance and operations hardening.

## Preconditions

- `scripts/validate-rollback.sh` passes on the release candidate.
- `l4-tunnel-slo` dashboard and `l4-tunnel-slo` alerts are active.
- No unresolved `P0` or `P1` incidents in the previous 24 hours.

## Baseline metrics (pre-canary)

- Source: `scripts/perf-harness.sh` + production dashboard 24h lookback.
- Latest synthetic baseline (local):
  - First-connect p95: `~0.297s`
  - Warm-idle reuse p95: `~0s`
  - Relay stream error ratio: `<2%`
  - Artifact: `.tmp/perf-harness/perf-harness-20260227T062341Z.txt`

## Staged rollout sequence

1. **Stage 0: shadow/preflight (`0% traffic`, 15 min)**
   - Deploy canary binaries and keep user traffic pinned to stable.
   - Confirm metrics pipeline and alert wiring.

2. **Stage 1: internal tenants (`5% traffic`, 30 min)**
   - Scope: internal staff/test tenants only.
   - Promote only if all success criteria hold for full window.

3. **Stage 2: early adopters (`20% traffic`, 60 min)**
   - Scope: low-risk opted-in tenants.
   - Freeze if any failure trigger trips.

4. **Stage 3: broad canary (`50% traffic`, 120 min)**
   - Include mixed tenant sizes and regions.
   - Require two consecutive healthy 30-minute windows before full rollout.

5. **Stage 4: general availability (`100% traffic`)**
   - Keep elevated monitoring for 24 hours.

## Success criteria (all stages)

- First-connect latency p95 `< 1.8s`.
- Warm-idle reuse latency p95 `< 0.2s`.
- Stream error ratio `< 2%` sustained.
- Reconnect attempt rate increase `< 30%` versus pre-canary baseline.
- Policy deny rate remains within expected policy-change envelope (no unexplained spike >2x baseline).

## Failure triggers

- First-connect p95 `>= 2.0s` for 10 minutes.
- Stream error ratio `>= 2%` for 10 minutes.
- Reconnect churn `>= 25/sec` for 15 minutes.
- Unexplained policy deny spike `>= 5/sec` for 15 minutes.
- Auth/session failure rate `>= 2/sec` for 10 minutes.
- Subscription lag p95 `>= 5s` for 10 minutes.
- Diagnostics export failure rate `> 0` for 10 minutes.
- Any customer-visible `P1` incident attributed to canary build.

## Rollback criteria

- Any failure trigger above immediately blocks stage promotion.
- Stage 2+ trigger forces rollback to last known good release.
- After rollback, rerun `scripts/validate-rollback.sh` and confirm alerts recover before resuming rollout.

Execution details and comms flow live in `infra/ops/rollout/canary-runbook.md`.
