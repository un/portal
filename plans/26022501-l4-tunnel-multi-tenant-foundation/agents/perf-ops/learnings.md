# Perf/Ops Learnings

Track scope: performance harness, tuning, dashboards, alerts, production readiness, and canary rollout.

Prepend new entries at the top.

## 2026-02-27 - FF-only integration branch created from origin main

- Context: Rebuilt M8 delivery on `opencode/m8-perf-ops-v3` by cherry-picking validated M8 commits onto latest `origin/main`.
- Learning: Keeping M8 as a linear cherry-picked stack from `origin/main` reduces integrator friction for `git merge --ff-only` handoff.
- Action taken: Created fresh branch from `origin/main`, reapplied M8 commits, and re-ran validation commands.
- Needs cross-track share: yes
- Follow-up: Integrator can fast-forward merge this branch after final checks.

## 2026-02-27 - M8 handoff validation is script-first

- Context: Final M8 delivery validation and integration handoff prep.
- Learning: Keeping perf, rollback, and canary checks executable (`perf-harness` + `validate-rollback`) makes rebased handoff reproducible for integrator fast-forward.
- Action taken: Re-ran M8 validation commands on rebased branch and marked steps 78-82 complete in plan tracking.
- Needs cross-track share: no
- Follow-up: Integrator can use the same commands as merge gates for M8 acceptance.

## 2026-02-27 - Canary rollout staged with hard promotion gates

- Context: M8 step 82 staged canary definition.
- Learning: Canary safety improves when each stage has fixed duration, traffic scope, and measurable promote/rollback thresholds tied to existing alerts.
- Action taken: Added canary rollout plan and execution runbook in `infra/ops/rollout`, including baseline perf artifact reference and rollback triggers.
- Needs cross-track share: yes
- Follow-up: Integrator should wire stage metadata and metric snapshots into deploy automation outputs.

## 2026-02-27 - Rollback validation gate scripted

- Context: M8 step 81 production readiness and rollback validation.
- Learning: Readiness sign-off is more reliable when rollback checks are executable (not only documented), combining security deny/revoke tests with perf sanity in one command.
- Action taken: Added `scripts/validate-rollback.sh` and readiness docs under `infra/ops/readiness` with latest passing validation evidence.
- Needs cross-track share: no
- Follow-up: Reuse `validate-rollback.sh` in pre-canary and post-rollback automation.

## 2026-02-27 - Observability contract finalized for rollout

- Context: M8 step 80 dashboards/alerts/runbook completion.
- Learning: Operations need one explicit metrics contract spanning relay counters, runtime latency/reconnect histograms, and deny-reason counters to keep dashboard and alert semantics consistent across tracks.
- Action taken: Added observability metric contract, dashboard spec, Prometheus alerts, and an on-call runbook under `infra/ops/observability`.
- Needs cross-track share: yes
- Follow-up: Runtime and control-plane should emit the expected `tunnel_*` metrics before production canary.

## 2026-02-27 - Reconnect and forwarding defaults tuned

- Context: M8 step 79 tuning pass using the new perf harness.
- Learning: Tightening first-connect timeout to `1.8s`, moving reconnect defaults to `50ms/350ms/x1.8`, and adding jitter (`0.2`) cuts first-connect p95 from about 343ms to about 305ms in synthetic runs while reducing synchronized retries.
- Action taken: Updated runtime reconnect/on-demand defaults, added jitter bounds test coverage, raised relay forward buffer to `64KiB`, and documented measured deltas in `infra/ops/performance-tuning.md`.
- Needs cross-track share: yes
- Follow-up: Use reconnect-attempt metrics and jitter-aware delay histograms in the M8 observability dashboard design.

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
