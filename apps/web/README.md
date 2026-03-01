# Web App

Home of the Next.js control panel and auth/onboarding flows.

## Routes

- `/`: control panel overview and links.
- `/login`: backend auth-code exchange that creates `portal_session` and `portal_refresh` cookies.
- `/onboarding`: live network creation and node enrollment mutations.
- `/policies`: live policy read/write with optimistic rollback UX.
- `/monitoring`: live active-port monitoring + audit feed + revoke action.

Protected routes (`/onboarding`, `/policies`, `/monitoring`) are guarded by `src/middleware.ts`.

## Tests

- Unit + integration: `pnpm --filter @portal/web test`
- Live smoke (env-gated):
  - `LIVE_BACKEND_E2E=1`
  - `LIVE_CONTROL_BACKEND_ENDPOINT`
  - `LIVE_WEB_ACCESS_TOKEN` (or `LIVE_CONTROL_BACKEND_TOKEN`)
  - optional write/read fixture vars: `LIVE_WEB_NETWORK_ID`, `LIVE_WEB_SERVER_NODE_ID`, `LIVE_WEB_REMOTE_PORT`
