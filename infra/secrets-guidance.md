# Environment and Secrets Guidance

## Local Development

1. Copy each template to a local file:
   - `.env.example` -> `.env.local`
   - `apps/web/.env.example` -> `apps/web/.env.local`
   - `apps/relay/.env.example` -> `apps/relay/.env.local`
   - `apps/agent-cli/.env.example` -> `apps/agent-cli/.env.local`
2. Replace all `replace-me` values with local test credentials.
3. Never commit real tokens, secrets, or private keys.

## CI

- Store CI secrets in repository/organization secret storage.
- Required CI secret names (initial set):
  - `AUTH_CLIENT_ID`
  - `AUTH_CLIENT_SECRET`
  - `CONTROL_BACKEND_TOKEN`
  - `AGENT_SESSION_TOKEN`
- CI should inject secrets as environment variables at runtime.

## Guardrails

- Templates are committed; real secret values are not.
- Rotate any secret immediately if it is exposed in logs or commits.
- Prefer short-lived credentials for local and CI workflows.
