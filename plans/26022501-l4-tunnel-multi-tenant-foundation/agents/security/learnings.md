# Security Track Learnings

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
