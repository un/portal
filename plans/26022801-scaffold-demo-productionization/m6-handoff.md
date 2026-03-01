# M6 Handoff - Web surface production integration (steps 57-69)

Date: 2026-03-01
Milestone: `M6`
Branch/worktree: `opencode/crisp-comet`

## Completed scope (steps 57-69)

- Scope audit: `steps.json` serials `57-69` are `completed=true`.
- Scope safety: diff of `steps.json` confirms only serials `57-69` were toggled from `false -> true`; no toggles outside milestone range.
- M7+ integrity: serials `70-90` remain `completed=false`.

## Objective-by-objective quality audit (57-69)

- Step 57 (API boundary): server boundary in `apps/web/src/lib/control-api.ts` and browser boundary in `apps/web/src/lib/web-surface-client.ts` isolate transport details from page components.
- Step 58 (real login): backend-backed login start/exchange/validate in `apps/web/src/app/login/actions.ts` + `apps/web/src/lib/admin-workflows.ts` with secure cookie handling in `apps/web/src/lib/session.ts`.
- Step 59 (network mutation): backend mutation wired via `createNetwork` workflow and `/api/web/onboarding/network` route with tenant scope checks (`org_id` match enforcement).
- Step 60 (node enrollment): backend enrollment wired via `enrollNode` workflow and `/api/web/onboarding/node` route returning node + bootstrap token + CLI command artifacts.
- Step 61 (policy read/write): live typed read/write via `listPolicies` and `upsertPolicy` paths in `control-api` and `apps/web/src/app/api/web/policies/route.ts`.
- Step 62 (active port monitoring): live query + subscription batch flow in `loadMonitoringSnapshot` and `readSubscriptionBatch`, with event ordering and disconnect handling.
- Step 63 (audit feed): backend-backed scoped/paged retrieval in `apps/web/src/app/api/web/audit/route.ts` and `loadAuditFeed`.
- Step 64 (session/scope middleware): centralized protected-route enforcement in `apps/web/src/middleware.ts` with session validation and org scope checks.
- Step 65 (optimistic UX): deterministic optimistic update + rollback logic implemented in policy console and reducer tests (`apps/web/src/app/policies/policies-console.tsx`, `apps/web/src/lib/admin-workflows.policy-monitoring.test.ts`).
- Step 66 (revoke flow): backend revoke mutation wired (`/api/web/revoke`) and draining semantics reflected in monitoring state.
- Step 67 (integration suite): integration coverage for login/onboarding/policy/monitoring/revoke happy + failure paths in `apps/web/src/lib/admin-workflows.integration.test.ts`.
- Step 68 (live smoke): env-gated live smoke in `apps/web/src/lib/web-live-contract-smoke.test.ts` and wrapper `scripts/web-live-smoke-tests.sh` with safe skip.
- Step 69 (demo store removal): deleted `apps/web/src/lib/control-plane.ts` and old tests; runtime guard test in `apps/web/src/lib/runtime-paths.test.ts` asserts no app route imports demo store helpers.

## Contract and compatibility checks

- API contract version pinned to `api-v1` through header in `control-api` client and typed DTOs.
- Error envelope compatibility preserved through `ControlApiError` mapping (`code`, `retry`, `op`, `request_id`, `details`) aligned with `packages/control-backend/errors.go` semantics.
- Session lifecycle alignment with M1/M3 contracts:
  - cookie names: `portal_session`, `portal_refresh`
  - secure/httpOnly/sameSite policy enforced in `session.ts`
  - expired/invalid token behavior mapped to auth-required flow
- Tenant isolation centralized and consistent:
  - middleware scope gate for protected routes
  - workflow-level org checks after backend mutations/reads
- Additive-only compatibility:
  - no changes to `agent.status.v1` / `agent.diagnostics.v1`
  - web additions are additive endpoint usage and typed facade fields.

## Demo-store removal proof

- Removed files:
  - `apps/web/src/lib/control-plane.ts`
  - `apps/web/src/lib/control-plane.test.ts`
  - `apps/web/src/lib/control-plane.policy-monitoring.test.ts`
- Import/search proof:
  - grep for demo-store symbols in `apps/web/src` only matches `apps/web/src/lib/runtime-paths.test.ts` assertions and no production runtime path.

## Files changed

### Code

- `apps/web/src/lib/control-api.ts`
- `apps/web/src/lib/session.ts`
- `apps/web/src/lib/admin-workflows.ts`
- `apps/web/src/lib/web-surface-client.ts`
- `apps/web/src/middleware.ts`
- `apps/web/src/app/api/web/_shared.ts`
- `apps/web/src/app/api/web/onboarding/network/route.ts`
- `apps/web/src/app/api/web/onboarding/node/route.ts`
- `apps/web/src/app/api/web/policies/route.ts`
- `apps/web/src/app/api/web/monitoring/route.ts`
- `apps/web/src/app/api/web/audit/route.ts`
- `apps/web/src/app/api/web/revoke/route.ts`
- `apps/web/src/app/login/actions.ts`
- `apps/web/src/app/login/page.tsx`
- `apps/web/src/app/onboarding/page.tsx`
- `apps/web/src/app/onboarding/onboarding-console.tsx`
- `apps/web/src/app/policies/page.tsx`
- `apps/web/src/app/policies/policies-console.tsx`
- `apps/web/src/app/monitoring/page.tsx`
- `apps/web/src/app/monitoring/monitoring-console.tsx`
- `apps/web/src/app/globals.css`

### Tests

- `apps/web/src/lib/control-api.test.ts`
- `apps/web/src/lib/session.test.ts`
- `apps/web/src/lib/admin-workflows.integration.test.ts`
- `apps/web/src/lib/admin-workflows.policy-monitoring.test.ts`
- `apps/web/src/lib/web-surface-client.test.ts`
- `apps/web/src/lib/web-live-contract-smoke.test.ts`
- `apps/web/src/lib/runtime-paths.test.ts`
- `apps/web/src/middleware.test.ts`
- `apps/web/vitest.config.ts`

### Removed demo files

- `apps/web/src/lib/control-plane.ts`
- `apps/web/src/lib/control-plane.test.ts`
- `apps/web/src/lib/control-plane.policy-monitoring.test.ts`

### Docs / scripts / plan metadata

- `apps/web/.env.example`
- `apps/web/README.md`
- `scripts/web-live-smoke-tests.sh`
- `scripts/README.md`
- `plans/26022801-scaffold-demo-productionization/m6-web-api-boundary.md`
- `plans/26022801-scaffold-demo-productionization/environment-contract.md`
- `plans/26022801-scaffold-demo-productionization/integration-test-tiers.md`
- `plans/26022801-scaffold-demo-productionization/steps.json`
- `plans/26022801-scaffold-demo-productionization/agents/web-surfaces/learnings.md`
- `plans/26022801-scaffold-demo-productionization/learnings.md`
- `plans/26022801-scaffold-demo-productionization/m6-handoff.md`

## Validation commands and outcomes

- `python3 -m json.tool plans/26022801-scaffold-demo-productionization/steps.json >/dev/null` -> PASS
- `pnpm --filter @portal/web lint` -> PASS
- `pnpm --filter @portal/web typecheck` -> PASS
- `pnpm --filter @portal/web test` -> PASS (`19 passed`, `2 skipped`)
- `pnpm --filter @portal/web test -- src/lib/admin-workflows.integration.test.ts` -> PASS (core operator integration flow suite runs green)
- `bash scripts/web-live-smoke-tests.sh` (no live env configured) -> PASS (safe `SKIP (live env not configured)`)
- `git status --short` post-validation -> PASS (no unrelated generated artifacts added)

## Live smoke setup / env notes

Required:

- `LIVE_BACKEND_E2E=1`
- `LIVE_CONTROL_BACKEND_ENDPOINT`
- `LIVE_WEB_ACCESS_TOKEN` (or fallback `LIVE_CONTROL_BACKEND_TOKEN`)

Optional fixtures for read/write slice:

- `LIVE_WEB_NETWORK_ID` (fallback `LIVE_CONTROL_BACKEND_NETWORK_ID`)
- `LIVE_WEB_SERVER_NODE_ID` (fallback `LIVE_CONTROL_BACKEND_SERVER_NODE_ID`)
- `LIVE_WEB_REMOTE_PORT` (fallback `LIVE_CONTROL_BACKEND_REMOTE_PORT`)
- `LIVE_WEB_POLICY_ACTION` (`allow` default, `deny` optional)

## Key design decisions

- Dual-facade model: keep backend API contract logic server-side (`control-api`) and expose UI-safe calls through internal `/api/web/*` routes (`web-surface-client`).
- Centralized auth/scope model: middleware gates route access; workflow helpers perform org-boundary checks on returned backend payloads.
- Subscription robustness: monitoring reducer is version-aware and treats revoke/policy-change topics as draining transitions.
- Live testing strategy: maintain deterministic default lane, with explicit env-gated live smoke for backend wiring drift detection.

## Risks / open items for M7-M8

- M7 should extend redaction and telemetry around `ControlApiError` while keeping envelope fields additive-only.
- M7 security hardening can add explicit CSRF token checks for mutating `/api/web/*` endpoints if policy requires stronger-than-same-site posture.
- M8 should run `scripts/web-live-smoke-tests.sh` only in trusted lanes with live credentials and keep safe-skip semantics for default CI.

## Ready for integration

ready for integration: yes
