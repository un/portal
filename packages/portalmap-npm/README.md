# @un/portalmap

npm distribution wrapper for the Go `portalmap` CLI.

## What this package does

- builds `apps/portalmap` Go CLI into `packages/portalmap-npm/bin/portalmap`
- exposes `portalmap` as npm bin entrypoint via `bin/portalmap.js`
- includes built binary in `npm pack` artifact

## Local dry run

From repository root:

```sh
npm --prefix packages/portalmap-npm pack
```

This triggers `prepack` and compiles the Go binary for the current host platform.
