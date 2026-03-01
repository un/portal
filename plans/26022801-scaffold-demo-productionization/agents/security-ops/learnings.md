# Local Learnings: security-ops

Track scope: secret handling, redaction, audit schema alignment, dashboards, alerts, and incident runbooks.

Prepend new entries at the top.

## 2026-03-01 - Chaos lane should assert fail-closed and recovery together

- Context: M7 step 78 control-plane outage testing across runtime, relay, and web.
- Learning: Pairing hard outage assertions (fail closed and no demo fallback) with transient recovery assertions (deterministic reconnect/next-call success) catches regression classes a single outage-only test misses.
- Action taken: Added runtime outage test, web outage/recovery test, and a single wrapper script plus runbook for deterministic chaos execution (`scripts/control-plane-chaos-tests.sh`, `infra/ops/readiness/control-plane-chaos-runbook.md`).
- Needs cross-track share: yes
- Follow-up: Add this chaos wrapper as an env-gated CI lane during M8 to keep failure handling and fallback invariants locked.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
