# Environment and Secrets Guidance

This document hardens secret handling for runtime (`agent-cli`), relay, and web production paths.

## Canonical templates

- `.env.example`
- `apps/agent-cli/.env.example`
- `apps/relay/.env.example`
- `apps/web/.env.example`

Only template files are committed. Real values must stay in local `.env.local`, CI secret stores, or deployment secret managers.

## Secret classes

| Class | Variables | Rotation target | Notes |
| --- | --- | --- | --- |
| High | `AUTH_CLIENT_SECRET`, `CONTROL_BACKEND_TOKEN`, access/refresh/bootstrap tokens, live smoke tokens | immediate on exposure (same day) | Treat as credential-compromise severity. |
| Medium | `AUTH_CLIENT_ID`, `CONTROL_BACKEND_CLIENT_ID` | next release window | IDs are less sensitive but still private in internal environments. |
| Low | non-secret toggles/timeouts/URLs | standard config management | Ensure URLs do not embed credentials in query strings. |

## Local development

1. Copy each template to its local override file.
2. Replace any `replace-me` value with short-lived local credentials.
3. Keep `CONTROL_BACKEND_MODE=mock` by default unless explicitly running live checks.
4. Never use shell history, screenshots, or test fixtures to store raw secrets.

## CI and deployment

- CI/deployment must inject secret values at runtime from managed secret storage.
- Required high-sensitivity values for live lanes:
  - `AUTH_CLIENT_SECRET`
  - `CONTROL_BACKEND_TOKEN`
  - `LIVE_CONTROL_BACKEND_TOKEN` (live gated suites)
  - `LIVE_WEB_ACCESS_TOKEN` (optional override for web live smoke)
- Secret material must never be committed, echoed, or persisted in test artifacts.

## Logging and diagnostics guardrails

- Default logs, status output, and diagnostics must redact token values.
- Endpoint/query logging must strip credential-bearing query parameters.
- `agent diagnostics` default output must only include token fingerprints or `<redacted>` markers.
- If a local debug flow intentionally disables redaction, output must stay local and must not be uploaded to CI artifacts.

## Validation checklist before handoff

- `*.env.example` files include all currently supported runtime vars for control backend wiring.
- Live-gated scripts safely skip without required env (`exit 0` with explicit skip reason).
- Secret/token scan checks pass on diagnostics/log fixtures.

## Incident response for exposure

1. Revoke or rotate affected credential(s).
2. Remove exposed values from logs/artifacts where possible.
3. Record incident timeline and impacted scope in ops notes.
4. Re-run redaction checks before restoring normal operations.
