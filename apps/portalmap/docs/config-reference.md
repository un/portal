# portalmap config reference

This is the full contract for `portalmap.config.json` (repo root) and `package.json#portalmap` (app-level).

## File locations

- Root config: `<repo-root>/portalmap.config.json`
- App config: `<service-dir>/package.json` under `portalmap`

`portalmap` discovers repo context from git and discovers service context from nearest `package.json` under the current working directory.

## Root schema (`portalmap.config.json`)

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

### `schema_version`

- Type: integer
- Default: `1` when omitted or `0`
- Current supported value: `1`

### `services`

- Type: object keyed by package name (for example `@portal/web`)
- Value schema: `{ "suffix": <int 0..99> }`
- Validation:
  - `suffix` must be integer in `0..99`
  - Duplicate suffixes across services fail validation during diagnostics/run

### `navigator.bind_host`

- Type: string
- Current state: accepted in schema; runtime currently uses navigator defaults (`127.0.0.1`) unless command/runtime wiring adds host override.

### `env.inject_urls`

- Type: boolean
- Default: `true`
- Behavior:
  - `true`: inject `URL_<SAFE_NAME>` for services
  - `false`: omit URL variables

### `env.inject_services_json`

- Type: boolean
- Default: `true`
- Behavior:
  - `true`: inject `PORTALMAP_SERVICES_JSON`
  - `false`: omit JSON blob variable

## App schema (`package.json#portalmap`)

```json
{
  "name": "@portal/web",
  "portalmap": {
    "suffix": 0
  }
}
```

### `portalmap.suffix`

- Type: integer `0..99`
- Optional
- Used as app-level suffix source in precedence resolution

## Suffix precedence and conflict rules

Resolution order:

1. CLI flag `-s`/`--suffix`
2. App config `package.json#portalmap.suffix`
3. Root config `portalmap.config.json#services.<package>.suffix`

Rules:

- CLI suffix wins when provided.
- If app and root both define suffix for same package, values must match.
- Missing suffix after precedence resolution fails with `SUFFIX_UNRESOLVED`.
- Duplicate suffixes across resolved services fail with `SUFFIX_COLLISION`.

## Service map and env validation

Before launching child process, `portalmap` builds a service suffix map from workspace packages and config sources.

Validation includes:

- missing suffixes
- duplicate suffixes
- app/root source conflicts
- env token normalization collisions

Diagnostics are surfaced in:

- `portalmap status --json` under `service_contract`
- `portalmap doctor --json` under `service_contract`

## Unknown keys

- Unknown JSON keys are ignored by current parser (standard Go struct unmarshal behavior).
- Recommended practice: keep config minimal and use `doctor --json` for validation.

## Related commands

```sh
portalmap doctor --json
portalmap status --json
```
