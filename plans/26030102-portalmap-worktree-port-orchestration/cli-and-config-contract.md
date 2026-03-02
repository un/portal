# CLI and Config Contract

## CLI Command Surface

Implementation note:

- CLI is implemented in Go and compiled to `portalmap` binary.
- npm package `@un/portalmap` distributes this binary and exposes the same command surface.

- `portalmap -s <suffix> -- <command ...>`
- `portalmap --suffix <suffix> -- <command ...>`
- `portalmap status`
- `portalmap doctor`
- `portalmap nav`
- `portalmap gc`

`run` is implicit when a child command is provided. Optional explicit alias may be added later as `portalmap run -s 00 -- next dev`.

## Global Flags

- `--verbose`: include detailed lifecycle logs.
- `--json`: machine-readable output where applicable (`status`, `doctor`).
- `--state-file <path>`: test-only override; not recommended for standard use.

## Run Flags

- `-s`, `--suffix <0..99>`: required unless found in config layers.
- `--repo-root <path>`: optional override for debugging.
- `--no-retry`: disable bind-failure automatic retry.

## Root Config File

Path: `<repo-root>/portalmap.config.json`

Contract fields:

```json
{
  "schema_version": 1,
  "services": {
    "@portal/web": { "suffix": 0 },
    "@portal/api": { "suffix": 1 }
  },
  "navigator": {
    "bind_host": "127.0.0.1"
  },
  "env": {
    "inject_urls": true,
    "inject_services_json": true
  }
}
```

## Per-App Config in `package.json`

```json
{
  "name": "@portal/web",
  "portalmap": {
    "suffix": 0
  }
}
```

## Suffix Resolution Precedence

1. CLI flag
2. app `package.json` `portalmap.suffix`
3. root `portalmap.config.json` `services[packageName].suffix`
4. fail with actionable error

## Validation Rules

- Suffix must be integer in `0..99`.
- Package names must be unique in service map.
- After normalization, env names must not collide.
- Unknown keys are ignored but reported in `doctor` output.

## Doctor Checks

- Missing root config file when monorepo has multiple apps.
- Duplicate suffix assignments.
- Normalized env var collisions.
- Scripts that likely should be wrapped but are not (`dev`, `start` commands).
- State file and lock file permissions.

## Status Output

Human mode:

- per repo: active worktrees, cooldown worktrees
- per worktree: prefix, services, lease ages
- per suffix: alias status and target counts

JSON mode:

- stable schema with `schema_version`
- machine-readable timestamps in ISO-8601 UTC

## Error Envelope Guidance

Return stable error codes for automation:

- `CONFIG_NOT_FOUND`
- `SUFFIX_UNRESOLVED`
- `SUFFIX_COLLISION`
- `STATE_LOCK_TIMEOUT`
- `STATE_CORRUPT`
- `PREFIX_POOL_EXHAUSTED`
- `CHILD_BIND_FAILED`
