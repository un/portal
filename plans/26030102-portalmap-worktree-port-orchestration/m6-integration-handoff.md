# M6 Integration Handoff - Portalmap Worktree Port Orchestration

Date: 2026-03-02
Branch: `opencode/swift-garden`

## Commit hashes to integrate

1. `2c1a23e` - feat: add monorepo env injection contracts
2. `d0c56cd` - docs: record M6 env integration handoff

## Milestone and steps completed

- Milestone completed: `M6` (`step_range`: 46-54)
- `steps.json` status updated:
  - Steps 46-54: `completed=true`
  - Steps outside 46-54: unchanged

Completed steps:

| Step | Name | Evidence |
| --- | --- | --- |
| 46 | Implement package graph discovery | Workspace graph discovery from `package.json.workspaces` and `pnpm-workspace.yaml` is implemented in `apps/portalmap/internal/config/workspace_graph.go`, with root/app invocation coverage in `apps/portalmap/internal/config/workspace_graph_test.go`. |
| 47 | Implement suffix map builder | Precedence-aware service suffix map (`CLI > app > root` for current service, `app > root` for siblings), duplicate suffix rejection, and missing suffix diagnostics are implemented in `apps/portalmap/internal/config/service_suffix_map.go` and tested in `apps/portalmap/internal/config/service_suffix_map_test.go`. |
| 48 | Implement env name normalizer | Normalization/collision detection is enforced for full service maps during payload build in `apps/portalmap/internal/envmap/payload.go` and mapped to `ENV_NAME_COLLISION` in `apps/portalmap/internal/cli/run_wrapper.go` + `run_error_mapping_test.go`. |
| 49 | Inject current service env | Run wrapper now injects `PORT`, `PORTALMAP_PREFIX`, `PORTALMAP_SUFFIX`, `PORTALMAP_REPO_ID`, and `PORTALMAP_WORKTREE_ID` via `envmap.BuildPayload` in `apps/portalmap/internal/cli/run_wrapper.go`. |
| 50 | Inject sibling service ports | Deterministic sibling `PORT_<SAFE_NAME>` vars for all resolved services are emitted by `apps/portalmap/internal/envmap/payload.go` and verified by `TestRunWrapperInjectsEnvContract`. |
| 51 | Inject sibling service URLs | Config-toggled URL injection (`env.inject_urls`) emits `URL_<SAFE_NAME>` when enabled, wired through `ServiceSuffixMap.InjectURLs` and verified in `payload_test.go` and run integration tests. |
| 52 | Inject services JSON blob | Config-toggled `PORTALMAP_SERVICES_JSON` is emitted with `{suffix,port,url}` per service by `BuildPayload`, with consistency checks in `apps/portalmap/internal/envmap/payload_test.go` and `TestRunWrapperInjectsEnvContract`. |
| 53 | Add env contract tests | New tests cover workspace discovery, suffix map resolution, normalization collisions, payload correctness, error mapping, and wrapper env smoke across `internal/config`, `internal/envmap`, and `internal/cli`. |
| 54 | Publish integration examples | M6 adoption examples for root/app scripts, explicit vs config-driven suffixes, and sibling env consumption are published in `plans/26030102-portalmap-worktree-port-orchestration/m6-env-integration-examples.md`. |

## Env contract summary

- Current service receives: `PORT`, `PORTALMAP_PREFIX`, `PORTALMAP_SUFFIX`, `PORTALMAP_REPO_ID`, `PORTALMAP_WORKTREE_ID`.
- Sibling contract now injects deterministic `PORT_<SAFE_NAME>` for every resolved service and optional `URL_<SAFE_NAME>` when `env.inject_urls` is true (default true).
- Canonical blob contract now injects optional `PORTALMAP_SERVICES_JSON` when `env.inject_services_json` is true (default true).
- Safe-name normalization remains uppercase + non-alnum-to-underscore + collapse + trim; collisions fail before child launch with stable code `ENV_NAME_COLLISION`.

Example env set for `@portal/web` on prefix `31`:

```text
PORT=3107
PORTALMAP_PREFIX=31
PORTALMAP_SUFFIX=07
PORT_PORTAL_API=3101
URL_PORTAL_API=http://127.0.0.1:3101
PORTALMAP_SERVICES_JSON={"@portal/api":{"suffix":1,"port":3101,"url":"http://127.0.0.1:3101"},"@portal/web":{"suffix":7,"port":3107,"url":"http://127.0.0.1:3107"}}
```

## Metadata shape extension and compatibility

- Root config shape was extended in backward-compatible form in `apps/portalmap/internal/config/types.go`:
  - added optional `navigator.bind_host`
  - added optional `env.inject_urls`
  - added optional `env.inject_services_json`
- Existing configs remain compatible because new fields are optional and default behavior remains inject-on (`true`) when unset.
- Navigator resolver/chooser contracts from M5 were not modified, so chooser safety and behavior remain unchanged.

## Validation summary

- `go test ./...` (workdir `apps/portalmap`): pass
- `go test -race ./...` (workdir `apps/portalmap`): pass
- `go test ./internal/... -run 'Env|Suffix|Normalize|Collision'`: pass
- Wrapper env smoke: `go test ./internal/cli -run TestRunWrapperInjectsEnvContract -v`: pass

## Residual risks and M7 follow-ups

1. `doctor` and `status --json` do not yet surface the full resolved sibling env map/collision diagnostics; M7 should expose the same `BuildServiceSuffixMap` and normalization checks in operator tooling.
2. Workspace pattern expansion currently supports standard glob syntax from `filepath.Glob`; if teams rely on advanced workspace syntax, M7 can harden parser coverage.
3. Existing transient lock-contention flake remains in M7 hardening scope; M6 kept run lifecycle semantics stable and avoided allocator/state lock model changes.
