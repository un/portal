# M6 Web API Boundary, Session Middleware, and Live Smoke

Date: 2026-03-01
Milestone: `M6` (`57-69`)
Contract anchor: `api-v1` and `session-v1`

## API boundary

### Server-side boundary (`apps/web/src/lib/control-api.ts`)

- Single typed facade used by server workflows and API routes.
- Pins contract header `X-Portal-Api-Version: api-v1`.
- Maps error envelope -> `ControlApiError` with stable fields (`code`, `retry`, `op`, `requestId`, `status`).
- Covers auth/session, onboarding, policy read/write, active-port monitoring, audit feed, revoke, and event-stream parsing.

### Client-side boundary (`apps/web/src/lib/web-surface-client.ts`)

- UI code calls one browser facade; pages do not embed transport details.
- Browser traffic targets internal `/api/web/*` routes only.
- Internal routes translate UI requests into server workflow calls and return typed DTOs.

### Endpoint assumptions added in M6

The M1 contract already locked auth/session/policy/active-port/audit/event-subscribe operations. M6 adds typed web-onboarding/revoke route assumptions used by the web track:

- `POST /v1/networks`
  - request: `{ "name": "...", "cidr": "..." }`
  - response: `{ "network": { ... } }`
- `POST /v1/networks/{network_id}/nodes/enroll`
  - request: `{ "display_name": "..." }`
  - response: `{ "node": { ... }, "bootstrap_token": "...", "cli_command": "..." }`
- `POST /v1/nodes/{node_id}/revoke`
  - request: `{ "reason": "..." }`
  - response: `{ "node": { ... } }`

These remain additive and do not modify existing `api-v1` field semantics.

## Session + scope middleware behavior

Implementation: `apps/web/src/middleware.ts`

- Protected prefixes: `/onboarding`, `/policies`, `/monitoring`.
- Redirects to `/login?next=<path>` when any check fails.
- Checks:
  1. `portal_session` + `portal_org` cookies exist.
  2. Session token validates through `GET /v1/auth/session`.
  3. Validated `identity.org_id` matches `portal_org` cookie.
  4. Optional `org_id` query parameter matches cookie scope.
- On pass, middleware sets request header `x-portal-org` for downstream handlers.

Server workflow enforcement (`apps/web/src/lib/session.ts`) additionally validates/refreshes session before API mutations and list operations.

## Live smoke setup

Entry points:

- test file: `apps/web/src/lib/web-live-contract-smoke.test.ts`
- wrapper script: `scripts/web-live-smoke-tests.sh`

Required env:

- `LIVE_BACKEND_E2E=1`
- `LIVE_CONTROL_BACKEND_ENDPOINT`
- one of `LIVE_WEB_ACCESS_TOKEN` or `LIVE_CONTROL_BACKEND_TOKEN`

Optional fixture env for richer read/write smoke:

- `LIVE_WEB_NETWORK_ID` (fallback `LIVE_CONTROL_BACKEND_NETWORK_ID`)
- `LIVE_WEB_SERVER_NODE_ID` (fallback `LIVE_CONTROL_BACKEND_SERVER_NODE_ID`)
- `LIVE_WEB_REMOTE_PORT` (fallback `LIVE_CONTROL_BACKEND_REMOTE_PORT`)
- `LIVE_WEB_POLICY_ACTION` (`allow` or `deny`, default `allow`)

Behavior when env is absent:

- tests and wrapper script exit with explicit `SKIP (live env not configured)` messaging.
- default deterministic test lane remains green without secrets.
