# M1 Step 3 - Environment and Secret Contract

Date locked: 2026-02-28
Contract version: `env-v1`

This contract defines required and optional environment inputs for local development, CI, and deployed environments while scaffold/demo paths are replaced.

## Canonical Sources

- Root defaults: `.env.example`
- Agent CLI template: `apps/agent-cli/.env.example`
- Relay template: `apps/relay/.env.example`
- Web template: `apps/web/.env.example`
- Secret handling rules: `infra/secrets-guidance.md`

Template files above must stay synchronized with this contract.

## Shared Variables

| Variable | Secret | Local | CI | Deployed | Default | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `TUNNEL_ENV` | no | required | required | required | `development` | One of `development`, `staging`, `production`; drives mode-safe defaults. |
| `LOG_LEVEL` | no | optional | optional | required | `info` | Root log level fallback when app-specific level is absent. |
| `IDLE_TIMEOUT_MINUTES` | no | optional | optional | optional | `15` | Warm-idle behavior tuning; must be integer `>=1`. |

## Agent CLI Variables

| Variable | Secret | Local | CI | Deployed | Default | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `AGENT_MODE` | no | required | optional | required | `client` | `client` or `server`; command-specific overrides allowed. |
| `AGENT_LOG_LEVEL` | no | optional | optional | required | `info` | CLI/runtime log level. |
| `RELAY_URL` | no | required | required | required | `ws://localhost:9443` | Relay endpoint used by runtime data path. |
| `CONTROL_BACKEND_MODE` | no | required | required | required | `mock` | Allowed values: `mock`, `live`. `live` is mandatory outside local-only dev. |
| `CONTROL_BACKEND_ENDPOINT` | no | required | required | required | `http://localhost:3210` | Base URL for backend adapter transport. |
| `CONTROL_BACKEND_CLIENT_ID` | no | optional | optional | required | `control-backend` | Logical caller identity sent to backend adapter transport. |
| `CONTROL_BACKEND_QUERY_TIMEOUT` | no | optional | optional | optional | `2s` | Duration for query operations. |
| `CONTROL_BACKEND_MUTATION_TIMEOUT` | no | optional | optional | optional | `2s` | Duration for mutation operations. |
| `CONTROL_BACKEND_SUBSCRIPTION_OPEN_TIMEOUT` | no | optional | optional | optional | `3s` | Timeout budget for opening realtime subscriptions. |
| `CONTROL_BACKEND_HEALTH_TIMEOUT` | no | optional | optional | optional | `2s` | Timeout budget for backend health probes. |
| `CONTROL_BACKEND_RECONNECT_INITIAL_BACKOFF` | no | optional | optional | optional | `50ms` | Initial reconnect delay. |
| `CONTROL_BACKEND_RECONNECT_MAX_BACKOFF` | no | optional | optional | optional | `2s` | Upper cap for reconnect delay. |
| `CONTROL_BACKEND_RECONNECT_MAX_ATTEMPTS` | no | optional | optional | optional | `10` | Max reconnect attempts before giving up. |
| `CONTROL_BACKEND_RECONNECT_JITTER` | no | optional | optional | optional | `0.2` | Reconnect jitter fraction in `0..1`. |
| `CONTROL_BACKEND_TOKEN` | yes | optional | required (live jobs) | required (live mode) | none | Service token for backend adapter calls when live mode requires bearer auth. |
| `AGENT_SESSION_TOKEN` | yes | optional | optional | forbidden | none | Transitional local-only bootstrap var; production path must use persisted session store (`agent/session`). |

## Relay Variables

| Variable | Secret | Local | CI | Deployed | Default | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `RELAY_BIND_ADDR` | no | required | required | required | `0.0.0.0:9443` | Relay listener address for stream traffic. |
| `RELAY_METRICS_ADDR` | no | required | required | required | `127.0.0.1:9100` | Metrics and health listener address. |
| `CONTROL_BACKEND_MODE` | no | required | required | required | `mock` | Must match mode policy of rollout stage. |
| `CONTROL_BACKEND_ENDPOINT` | no | required | required | required | `http://localhost:3210` | Backend API endpoint for relay control operations. |
| `CONTROL_BACKEND_CLIENT_ID` | no | optional | optional | required | `control-backend` | Logical caller identity sent to backend adapter transport. |
| `CONTROL_BACKEND_QUERY_TIMEOUT` | no | optional | optional | optional | `2s` | Duration for query operations. |
| `CONTROL_BACKEND_MUTATION_TIMEOUT` | no | optional | optional | optional | `2s` | Duration for mutation operations. |
| `CONTROL_BACKEND_SUBSCRIPTION_OPEN_TIMEOUT` | no | optional | optional | optional | `3s` | Timeout budget for opening realtime subscriptions. |
| `CONTROL_BACKEND_HEALTH_TIMEOUT` | no | optional | optional | optional | `2s` | Timeout budget for backend health probes. |
| `CONTROL_BACKEND_RECONNECT_INITIAL_BACKOFF` | no | optional | optional | optional | `50ms` | Initial reconnect delay. |
| `CONTROL_BACKEND_RECONNECT_MAX_BACKOFF` | no | optional | optional | optional | `2s` | Upper cap for reconnect delay. |
| `CONTROL_BACKEND_RECONNECT_MAX_ATTEMPTS` | no | optional | optional | optional | `10` | Max reconnect attempts before giving up. |
| `CONTROL_BACKEND_RECONNECT_JITTER` | no | optional | optional | optional | `0.2` | Reconnect jitter fraction in `0..1`. |
| `CONTROL_BACKEND_TOKEN` | yes | optional | required (live jobs) | required (live mode) | none | Relay control token; rotate independently from agent token material. |

## Web Variables

| Variable | Secret | Local | CI | Deployed | Default | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `NEXT_PUBLIC_APP_NAME` | no | optional | optional | optional | `Tidy Planet Control` | UI-only label. |
| `NEXT_PUBLIC_CONTROL_API_BASE_URL` | no | required | required | required | `http://localhost:8080` | Public API base for browser requests. |
| `WEB_LOGIN_REDIRECT_URI` | no | optional | optional | required | `http://localhost:3000/login/callback` | Redirect URI sent in login start exchange request. |
| `AUTH_ISSUER_URL` | no | required | required | required | none | OIDC issuer or equivalent auth authority endpoint. |
| `AUTH_CLIENT_ID` | yes | required | required | required | none | Server-side auth client identifier. |
| `AUTH_CLIENT_SECRET` | yes | required | required | required | none | Server-side auth secret; never exposed to browser bundles. |

## CI-Only Gate Variables

| Variable | Secret | Required when | Notes |
| --- | --- | --- | --- |
| `LIVE_BACKEND_E2E` | no | Running live backend integration tier | When unset or `0`, live tests must skip without failure. |
| `LIVE_CONTROL_BACKEND_ENDPOINT` | no | `LIVE_BACKEND_E2E=1` | Endpoint for live adapter harness. |
| `LIVE_CONTROL_BACKEND_TOKEN` | yes | `LIVE_BACKEND_E2E=1` | Token for live integration jobs; separate from default CI secrets. |
| `LIVE_WEB_ACCESS_TOKEN` | yes | Running web live smoke reads/writes | Optional override token for web live smoke; falls back to `LIVE_CONTROL_BACKEND_TOKEN`. |
| `LIVE_WEB_NETWORK_ID` | no | Running web live smoke read/write checks | Optional fixture network id; falls back to `LIVE_CONTROL_BACKEND_NETWORK_ID`. |
| `LIVE_WEB_SERVER_NODE_ID` | no | Running web live write checks | Optional fixture server node id; falls back to `LIVE_CONTROL_BACKEND_SERVER_NODE_ID`. |
| `LIVE_WEB_REMOTE_PORT` | no | Running web live write checks | Optional fixture remote port; falls back to `LIVE_CONTROL_BACKEND_REMOTE_PORT`. |
| `LIVE_WEB_POLICY_ACTION` | no | Running web live write checks | Desired policy action for live write smoke (`allow` default, `deny` optional). |
| `LIVE_CONTROL_BACKEND_NETWORK_ID` | no | Running web live smoke fixture fallbacks | Shared fixture network id used when `LIVE_WEB_NETWORK_ID` is unset. |
| `LIVE_CONTROL_BACKEND_SERVER_NODE_ID` | no | Running web live smoke fixture fallbacks | Shared fixture server node id used when `LIVE_WEB_SERVER_NODE_ID` is unset. |
| `LIVE_CONTROL_BACKEND_REMOTE_PORT` | no | Running web live smoke fixture fallbacks | Shared fixture remote port used when `LIVE_WEB_REMOTE_PORT` is unset. |

## Secret Contract Rules

1. Secrets must come from secret stores (CI secrets manager, deployment secret manager, local `.env.local` excluded from git).
2. Any value marked `Secret=yes` is redacted in logs, `status`, and diagnostics outputs by default.
3. `CONTROL_BACKEND_TOKEN`, `AUTH_CLIENT_SECRET`, and refresh/access/bootstrap tokens are rotation class `high`; rotate immediately on exposure.

## Validation Contract

- Startup/config validation must fail fast when a required variable for active mode is missing.
- `CONTROL_BACKEND_MODE=live` with missing `CONTROL_BACKEND_ENDPOINT` or required token must be a typed configuration error.
- CI pipelines must enforce that live-gated jobs require the live variable set and skip otherwise.

## Ownership

- `architecture-foundation`: contract authority for variable naming and required/optional policy.
- `control-plane-integration`: backend mode and endpoint/token semantics.
- `agent-cli-runtime`, `relay-data-plane`, `web-surfaces`: app-specific loader/validation wiring.
- `security-ops`: secret redaction and rotation policy enforcement.
