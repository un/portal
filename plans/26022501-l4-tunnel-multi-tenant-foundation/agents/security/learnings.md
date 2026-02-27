# Security Track Learnings

## 2026-02-26 - M6 handoff rebase and security regression sweep is clean

- Step: M6/S67-S68 handoff
- Context: Final branch preparation before integration required rebase + targeted security regression checks.
- Learning: Current M6 changes replay cleanly on `origin/main`; targeted deny/revoke/drain/audit assertions remain stable after rebase.
- Action taken: Rebased on latest `origin/main` and re-ran cross-tenant deny, revocation+drain, negative auth/policy, and deny/revoke audit assertions.
- Follow-up: Keep these focused test selectors in integration CI to catch regressions on future runtime/control wiring.

## 2026-02-26 - Step 68 revocation events now trigger deterministic drain and immediate deny gates

- Step: M6/S68
- Context: Added revocation-focused security tests for runtime drain gating, policy revocation immediate deny behavior, and post-revocation access loss.
- Learning: A lightweight watcher over realtime topics (`token.revoke`, `policy.change`) is enough to deterministically move runtime into drain mode and block new stream admission immediately.
- Action taken: Added `RevocationWatcher` with audit hooks + tests in runtime, relay policy-revocation deny test, and Convex test asserting post-revocation mapping reads fail with `POLICY_DENIED`.
- Follow-up: Wire runtime watcher to real control-backend subscription loop so production runtime consumes revoke/policy events directly.

## 2026-02-26 - Step 67 cross-tenant and bypass denies now emit auditable decisions

- Step: M6/S67
- Context: Added security coverage for cross-tenant stream opens, mapping read denial, and policy bypass attempts.
- Learning: Deny-path tests are stronger when relay open-stream checks emit structured decision reasons (`route_tenant_mismatch`, `policy_denied`) that can be asserted directly.
- Action taken: Added relay open-stream audit hook + deny tests, and Convex function tests for cross-tenant mapping-read and policy-change bypass denial.
- Follow-up: Step 68 should verify revocation-triggered drain behavior and immediate deny semantics for new stream attempts.

This is the local learning log for the security hardening track (M6).

- Prepend new entries at the top after each completed step.
- Record blockers with context, attempted fix, and recommended next action.

Template:

## YYYY-MM-DD - <short title>

- Step:
- Context:
- Learning:
- Action taken:
- Follow-up:
