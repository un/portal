# Local Learnings: security-ops

Track scope: secret handling, redaction, audit schema alignment, dashboards, alerts, and incident runbooks.

Prepend new entries at the top.

## 2026-03-01 - M7 handoff quality improves with completion-diff proof and deterministic command evidence

- Context: Final M7 handoff audit for steps 70-79.
- Learning: Verifying step completion toggles against `main` and pairing that with explicit redaction/probe/chaos command evidence prevents ambiguous "done" claims and catches scope drift early.
- Action taken: Added `m7-handoff.md` with objective-by-objective pass/fail audit, command outputs (including safe-skip live lanes), and explicit security/ops evidence mapping.
- Needs cross-track share: yes
- Follow-up: Require this handoff format for M8 gates, especially CI lane additions and final sign-off.

## 2026-03-01 - Threat model updates are most useful when tied to concrete tests and runbooks

- Context: M7 step 79 threat model addendum publication.
- Learning: Threat tables become actionable when each threat row points to a specific mitigation artifact and a directly runnable verification test or command.
- Action taken: Added M7 threat model addendum with explicit residual risks and sign-off record, then linked it from readiness docs (`infra/ops/readiness/threat-model-addendum.md`, `infra/ops/readiness/production-readiness-checklist.md`, `infra/README.md`).
- Needs cross-track share: yes
- Follow-up: M8 release sign-off should require every new risk to include one deterministic gate command and one incident/runbook reference.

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
