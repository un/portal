# portalmap

`portalmap` is a Go CLI for deterministic, worktree-safe local port orchestration.

It keeps service ports stable per worktree (`31xx` and above), reserves `30xx` for navigator aliases, and injects runtime env vars (`PORT`, `PORT_<SERVICE>`, `URL_<SERVICE>`, `PORTALMAP_SERVICES_JSON`) so local services do not cross-wire across active worktrees.

## Module layout

- `cmd/portalmap`: CLI entrypoint
- `internal/allocator`: prefix allocation, lease lifecycle, cooldown reclaim
- `internal/state`: lock-safe global state store + repair primitives
- `internal/config`: repo/package discovery, suffix resolution, service map
- `internal/envmap`: injected env contract generation
- `internal/navigator`: dynamic alias listeners and chooser rendering
- `internal/cli`: command wiring (`run`, `status`, `doctor`, `nav`, `gc`)

## Build and test

From `apps/portalmap`:

```sh
make test
make test-race
make build
make smoke-help
```

You can also run a full local release gate:

```sh
bash ./scripts/release-dry-run.sh
```

## Docs

- `apps/portalmap/docs/quickstart.md`
- `apps/portalmap/docs/config-reference.md`
- `apps/portalmap/docs/operations-runbook.md`

## npm wrapper (distribution)

The npm distribution wrapper lives at `packages/portalmap-npm`.

It builds the Go binary during pack time and ships the `portalmap` bin entrypoint as `@un/portalmap`.
