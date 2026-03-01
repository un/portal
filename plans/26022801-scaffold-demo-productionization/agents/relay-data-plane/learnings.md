# Local Learnings: relay-data-plane

Track scope: relay service assembly, stream wiring, metrics and audit integration, and transport hardening.

Prepend new entries at the top.

## 2026-02-28 - M5 handoff audits should diff completion flags against main and rerun focused relay gates

- Context: Milestone M5 handoff verification for steps 47-56.
- Learning: Scope drift is easiest to catch by comparing `steps.json` completion flags against `main` and rerunning targeted relay slices (open/data/close/deny/revoke, load-limit regression, TLS/mTLS positive+negative paths) instead of only broad package tests.
- Action taken: Verified only serials `47-56` toggled, reran focused relay test commands plus package-level suites, and confirmed clean workspace with no generated artifacts.
- Needs cross-track share: yes
- Follow-up: M6/M7/M8 handoffs should keep this same evidence pattern and explicitly note when no live-gated test lane exists for a milestone.

## 2026-02-28 - M5 relay production wiring is most stable when one service path owns auth, stream, cleanup, metrics, and revoke gates

- Context: Completed M5 steps 47-56 for control-backend wiring, stream open/data/close endpoints, session leases, warm-idle cleanup, metrics/audit, TLS/mTLS, e2e, and load/limit regression.
- Learning: Keeping the relay on one runtime path (session-open + open-stream + data/close + cleanup + revoke subscription) avoids duplicate state machines and preserves deny/revoke semantics while exposing observability through canonical `relay_*` and `tunnel_policy_deny_total` names.
- Action taken: Wired relay service to `backendruntime.LoadConfig`/`NewBackend`, added authenticated session and stream endpoints, integrated `CleanupScheduler` + `WarmIdleCache`, added structured audit emitter + revoke deny gating, exposed `/metrics`, added TLS/mTLS with reload hooks, and added focused e2e/load regression tests.
- Needs cross-track share: yes
- Follow-up: M6/M7 consumers should reuse the relay audit reason vocabulary and metric names as-is, and treat revoke-topic deny behavior as the canonical new-stream block condition.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
