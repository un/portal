# Environment Injection Contract

## Goals

- Keep current app startup dead simple (`PORT` works out of the box).
- Expose sibling service ports deterministically.
- Avoid accidental env name collisions.

## Required Variables for Current Service

- `PORT`: resolved numeric port for current service.
- `PORTALMAP_PREFIX`: assigned prefix integer (`31`, `32`, ...).
- `PORTALMAP_SUFFIX`: current service suffix integer (`0..99`).
- `PORTALMAP_REPO_ID`: resolved repo identity.
- `PORTALMAP_WORKTREE_ID`: resolved worktree identity.

## Sibling Service Variables

For every known service mapping in repo config:

- `PORT_<SAFE_NAME>`: numeric port for that sibling service in current prefix.
- `URL_<SAFE_NAME>`: optional URL form (`http://127.0.0.1:<port>`).

Example safe name normalization:

- `@portal/web` -> `PORTAL_WEB`
- env var keys:
  - `PORT_PORTAL_WEB`
  - `URL_PORTAL_WEB`

## Canonical JSON Variable

- `PORTALMAP_SERVICES_JSON` containing map of package names to `{suffix, port, url}`.

Example value:

```json
{
  "@portal/web": { "suffix": 0, "port": 3100, "url": "http://127.0.0.1:3100" },
  "@portal/api": { "suffix": 1, "port": 3101, "url": "http://127.0.0.1:3101" }
}
```

## Normalization Rules

- uppercase
- replace non-alphanumeric with `_`
- collapse repeated `_`
- trim leading and trailing `_`

Collision handling:

- if two package names normalize to same token, fail with `ENV_NAME_COLLISION` and actionable guidance

## Injection Scope

- Inject into child process only.
- Do not mutate parent shell env.

## Framework Notes

- Works with tools expecting `PORT` (`next dev`, express, vite custom wrappers).
- Frontend clients should consume sibling endpoints through app-level config, not direct process env in browser bundles unless intentionally exposed.

## Debugging Aids

- `portalmap status --json` should include computed sibling env map.
- `portalmap doctor` should validate normalized env key uniqueness and show sample keys.
