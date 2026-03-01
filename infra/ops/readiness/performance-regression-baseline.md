# Performance Regression Baseline (M8/Step85)

## Command

`PERF_BENCH_COUNT=3 PERF_BENCHTIME=20x bash scripts/perf-harness.sh`

## Baseline gates

- First-connect p95 must remain below `2.0s`.
- Warm-idle reuse p95 must remain below `0.2s`.
- Relay throughput should not regress materially against prior baseline window.

## Latest execution (local)

- Date: `2026-03-01`
- Result: `PASS`
- Artifact: `.tmp/perf-harness/perf-harness-20260301T171503Z.txt`

Measured highlights:

- First-connect p95: `~305ms`
- Warm-idle reuse p95: `<=0.003ms`
- Relay throughput p95: `~15,123 MiB/s`

## Regression assessment

- First-connect and warm-idle latency remain well inside canary trigger thresholds.
- Relay throughput remains in-family with prior tuning baseline (`infra/ops/performance-tuning.md`).
- No rollback trigger thresholds were crossed in this run.
