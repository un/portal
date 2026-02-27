# Performance Tuning Notes (M8/S79)

## Goals

- Keep first-connect behavior below the phase SLO budget (`p95 <= 2.0s`).
- Reduce reconnect burst synchronization under transient failures.
- Preserve warm-idle reuse so repeat connections avoid redial churn.

## Tuning Changes

1. `apps/agent-cli/internal/runtime/on_demand.go`
   - Default first-connect timeout lowered from `2s` to `1.8s` to enforce a sub-2s budget.
   - Default reconnect profile changed from `100ms -> 500ms (x2)` to:
     - `base=50ms`
     - `max=350ms`
     - `factor=1.8`
     - `jitter=0.2`

2. `apps/agent-cli/internal/runtime/reconnect.go`
   - Added bounded reconnect jitter support (`BackoffConfig.Jitter`) so clients do not retry in lockstep.
   - Added test coverage for jitter bounds.

3. `apps/relay/internal/relay/data_forward.go`
   - Increased forwarding copy buffer from `32KiB` to `64KiB` to improve throughput under sustained transfer.

## Harness Comparison (local synthetic run)

Harness command:

`PERF_BENCH_COUNT=3 PERF_BENCHTIME=20x bash scripts/perf-harness.sh`

| Metric | Before tuning | After tuning |
| --- | --- | --- |
| first-connect p95 | ~343ms | ~305ms |
| warm-idle reuse p95 | <=0.003ms | <=0.005ms |
| relay throughput p95 | >=7.6 GiB/s | >=8.8 GiB/s |

Notes:

- First-connect remains well under the sub-2s SLO target.
- Warm-idle reuse remains effectively immediate and continues to avoid redial attempts.
- Throughput remains stable with improved upper-percentile performance in repeated runs.
