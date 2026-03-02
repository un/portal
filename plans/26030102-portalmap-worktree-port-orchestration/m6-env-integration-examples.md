# M6 Env Integration Examples

## Root config example

`portalmap.config.json` at repo root:

```json
{
  "schema_version": 1,
  "services": {
    "@portal/web": { "suffix": 0 },
    "@portal/api": { "suffix": 1 },
    "@portal/worker": { "suffix": 2 }
  },
  "env": {
    "inject_urls": true,
    "inject_services_json": true
  }
}
```

## Per-app package example

`apps/web/package.json`:

```json
{
  "name": "@portal/web",
  "portalmap": {
    "suffix": 0
  },
  "scripts": {
    "dev": "portalmap -- next dev"
  }
}
```

`apps/api/package.json`:

```json
{
  "name": "@portal/api",
  "portalmap": {
    "suffix": 1
  },
  "scripts": {
    "dev": "portalmap -- go run ./cmd/api"
  }
}
```

## Explicit suffix invocation

Use explicit suffix when launching from a root script:

```sh
portalmap -s 00 -- pnpm --filter @portal/web dev:raw
```

## Config-driven suffix invocation

Use package/root config suffixes from app directories:

```sh
cd apps/web && portalmap -- next dev
cd apps/api && portalmap -- go run ./cmd/api
```

## Injected env contract

Every wrapped process receives:

- `PORT`
- `PORTALMAP_PREFIX`
- `PORTALMAP_SUFFIX`
- `PORTALMAP_REPO_ID`
- `PORTALMAP_WORKTREE_ID`
- `PORT_<SAFE_NAME>` for every known service
- `URL_<SAFE_NAME>` when `env.inject_urls` is enabled
- `PORTALMAP_SERVICES_JSON` when `env.inject_services_json` is enabled

Example values for `@portal/web` under prefix `31`:

```text
PORT=3100
PORTALMAP_PREFIX=31
PORTALMAP_SUFFIX=00
PORT_PORTAL_API=3101
URL_PORTAL_API=http://127.0.0.1:3101
```

## Sibling env consumption example

Node server snippet:

```js
const apiBase = process.env.URL_PORTAL_API || `http://127.0.0.1:${process.env.PORT_PORTAL_API}`
```

JSON blob usage:

```js
const services = JSON.parse(process.env.PORTALMAP_SERVICES_JSON || "{}")
const workerURL = services["@portal/worker"]?.url
```
