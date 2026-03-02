# Navigator Alias HTTP Contract

## Purpose

Define exact behavior for the `30xx` navigator alias ports.

## Listener Model

- Dynamic alias binding only for suffixes that currently have active targets.
- Alias port formula: `3000 + suffix`.
- Example:
  - suffix `00` -> alias `3000`
  - suffix `17` -> alias `3017`

## Bind Scope

- Host: localhost only (`127.0.0.1` default, optional `::1`).
- Never bind `0.0.0.0` in v1.

## Request Handling

For incoming request on alias port:

1. Resolve suffix from local listener port.
2. Lookup active targets for that suffix.
3. Always render chooser page.
4. Chooser lists all active targets with metadata:
   - repo name
   - branch
   - worktree path
   - target port
5. Generated links preserve path and query from incoming request.

## Redirect Semantics

- Chooser links point directly to target local app URLs.
- Optional helper endpoint may issue HTTP 307 redirects for explicit target selections.

## Response Contract

- Content type: `text/html; charset=utf-8`.
- Include refresh hint for stale target updates (short interval or manual refresh).
- If no active targets remain, render empty-state page with troubleshooting guidance.

## URL Preservation Rules

- Preserve request path exactly.
- Preserve query string exactly.
- Do not attempt hash preservation server-side.

## Safety Rules

- Target host must be `localhost` or `127.0.0.1`.
- Target port must exist in active state map for requested suffix.
- Ignore any externally provided redirect host.

## Observability

- Record chooser renders and selected targets in verbose logs.
- Expose simple in-memory counters:
  - chooser requests by suffix
  - target selections by suffix and worktree
  - no-target responses

## Failure Modes

- Alias bind fails because port occupied:
  - log warning and mark alias unavailable in status output
- State read failure:
  - return 503 page with retry instructions

## Optional Enhancements (not required for v1)

- sticky target preference by suffix
- compact JSON API for custom launcher UIs
