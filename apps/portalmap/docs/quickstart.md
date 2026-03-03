# portalmap quickstart

This guide covers first install, first run, and basic troubleshooting.

## Install

Choose one:

### npm distribution

```sh
npm install --save-dev @un/portalmap
```

Then run:

```sh
npx portalmap --help
```

### Local Go source checkout

From this repository:

```sh
go run ./apps/portalmap/cmd/portalmap --help
```

Or from `apps/portalmap`:

```sh
go run ./cmd/portalmap --help
```

## Minimal config

Create `portalmap.config.json` at repo root:

```json
{
  "schema_version": 1,
  "services": {
    "@portal/web": { "suffix": 0 },
    "@portal/api": { "suffix": 1 }
  },
  "env": {
    "inject_urls": true,
    "inject_services_json": true
  }
}
```

Each service can also define app-local suffix in its own `package.json`:

```json
{
  "name": "@portal/web",
  "portalmap": {
    "suffix": 0
  }
}
```

## Run examples

### App-invoked (config-driven suffix)

Run from app directory:

```sh
portalmap -- next dev
```

### Root-invoked (explicit suffix)

Run from repo root:

```sh
portalmap -s 00 -- pnpm --filter @portal/web dev:raw
```

## First-run checks

```sh
portalmap status
portalmap doctor
```

For machine-readable output:

```sh
portalmap status --json
portalmap doctor --json
```

## Common first-run troubleshooting

- `SUFFIX_UNRESOLVED`: set a suffix with `-s/--suffix`, `package.json#portalmap.suffix`, or `portalmap.config.json#services.<package>.suffix`.
- `SUFFIX_COLLISION`: fix conflicting app/root suffix definitions or duplicate service suffix values.
- `ENV_NAME_COLLISION`: rename packages that normalize to the same env token.
- `STATE_LOCK_TIMEOUT`: another process is holding state lock too long; retry and inspect stale processes.
- `STATE_CORRUPT`: run `portalmap gc --repair --dry-run`, then `portalmap gc --repair` if backup is valid.

## Release-facing command set

From `apps/portalmap`:

```sh
make release-check
```

From repository root (npm wrapper dry run):

```sh
npm --prefix packages/portalmap-npm pack
```
