# Local Learnings: web-surfaces

Track scope: replacing in-memory web state with backend APIs for auth, onboarding, policy, monitoring, and audit flows.

Prepend new entries at the top.

## 2026-03-01 - Handoff quality improves when step-toggle diff and focused integration tests are reported together

- Context: M6 handoff verification for steps 57-69.
- Learning: Pairing `steps.json` toggle diff proof (only 57-69 changed) with focused web integration checks (`admin-workflows.integration.test.ts`) gives a clearer integration signal than broad suite results alone.
- Action taken: Added step-toggle diff evidence, reran lint/typecheck/full web tests plus focused integration and safe-skip live smoke, and documented readiness + risks in `m6-handoff.md`.
- Needs cross-track share: yes
- Follow-up: M7/M8 handoffs should keep the same pattern (scope diff + focused gates + env-gated live check result) to reduce review ambiguity.

## 2026-03-01 - Web production wiring is cleaner with dual API boundaries and middleware-first auth checks

- Context: M6 steps 57-69 implementation for replacing in-memory web control-plane behavior.
- Learning: Keeping one typed backend facade (`control-api.ts`) plus one browser facade (`web-surface-client.ts`) prevents transport leakage into UI components and makes optimistic policy + monitoring/revoke flows easier to test against mocked contracts.
- Action taken: Added server/client API boundaries, protected `/api/web/*` route handlers, session/scope middleware with backend session validation, optimistic policy rollback UX, monitoring subscription reducer, env-gated live smoke test + wrapper script, and runtime-path isolation tests that block old demo-store imports.
- Needs cross-track share: yes
- Follow-up: M7 should reuse `ControlApiError` envelope fields (`code`, `retry`, `request_id`) for redaction/observability work and keep any new JSON fields additive unless contract version changes.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
