# Perf/Ops Learnings

Track scope: performance harness, tuning, dashboards, alerts, production readiness, and canary rollout.

Prepend new entries at the top.

## 2026-02-27 - Baseline perf harness landed

- Context: M8 step 78 performance harness for first-connect, warm-idle reuse, and throughput.
- Learning: Baseline synthetic runs are repeatable (first-connect p95 about 343ms with one transient retry, warm-idle reuse sub-microsecond, relay forwarding throughput p95 >7 GiB/s on local M3).
- Action taken: Added Go benchmark harnesses, `scripts/perf-harness.sh`, and nightly `perf-nightly` workflow artifact upload.
- Needs cross-track share: no
- Follow-up: Use this harness as the acceptance gate for reconnect/backoff and buffer-size tuning in step 79.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
