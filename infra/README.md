# Infra

Deployment manifests, CI-supporting infrastructure templates, and environment docs.

- `secrets-guidance.md`: local and CI secret handling rules.
- `packaging/macos`: launchd and install-template assets for macOS CLI packaging.
- `packaging/linux`: systemd and install-template assets for Linux CLI packaging.
- `ops/performance-tuning.md`: perf baseline/tuning decisions and measured harness deltas.
- `ops/observability`: dashboard specs, alert rules, audit schema contract, and on-call runbook for latency/errors/churn/denies.
- `ops/readiness`: production-readiness checklist, probe runbook, control-plane chaos runbook, threat model addendum, auth/enroll playbook, auth rollback plan, and rollback validation log.
- `ops/rollout`: canary rollout staging plan, success/failure criteria, and execution runbook.
