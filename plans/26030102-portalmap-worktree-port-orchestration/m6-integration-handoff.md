# M6 Integration Handoff - Portalmap Worktree Port Orchestration

Date: 2026-03-02
Branch: `opencode/swift-garden`

## Commit hashes to integrate (oldest to newest)

1. `2c1a23e` - feat: add monorepo env injection contracts
2. `d0c56cd` - docs: record M6 env integration handoff
3. `404a8f0` - docs: add M6 handoff commit references

## Milestone and steps completed

- Milestone completed: `M6` (`step_range`: 46-54)
- `steps.json` status:
  - Steps 46-54: `completed=true`
  - Steps outside 46-54: unchanged

Step-by-step evidence:

| Step | Name | Evidence |
| --- | --- | --- |
| 46 | Implement package graph discovery | `DiscoverPackageGraph` discovers workspace packages from root `package.json.workspaces` and `pnpm-workspace.yaml`, validates package names, and supports root/app invocation paths via `apps/portalmap/internal/config/workspace_graph.go` and `apps/portalmap/internal/config/workspace_graph_test.go`. |
| 47 | Implement suffix map builder | `BuildServiceSuffixMap` resolves current service (`CLI > app > root` via pre-resolved current suffix), siblings (`app > root`), rejects duplicate suffixes, and returns unresolved suffix remediation in `apps/portalmap/internal/config/service_suffix_map.go` with coverage in `apps/portalmap/internal/config/service_suffix_map_test.go`. |
| 48 | Implement env name normalizer | `envmap.BuildPayload` normalizes package names via `BuildNormalizedMap`; collisions fail pre-launch and map to `ENV_NAME_COLLISION` in `apps/portalmap/internal/cli/run_wrapper.go` and `apps/portalmap/internal/cli/run_error_mapping_test.go`. |
| 49 | Inject current service env | `BuildPayload` injects `PORT`, `PORTALMAP_PREFIX`, `PORTALMAP_SUFFIX`, `PORTALMAP_REPO_ID`, and `PORTALMAP_WORKTREE_ID`; wrapper wiring is in `apps/portalmap/internal/cli/run_wrapper.go`. |
| 50 | Inject sibling service ports | `BuildPayload` emits deterministic `PORT_<SAFE_APP_NAME>` keys for every resolved service in `apps/portalmap/internal/envmap/payload.go`; verified by `TestRunWrapperInjectsEnvContract` in `apps/portalmap/internal/cli/run_integration_test.go`. |
| 51 | Inject sibling service URLs | URL injection is controlled by `env.inject_urls` (`RootConfig.ShouldInjectURLs`) and emits `URL_<SAFE_APP_NAME>` when enabled, wired through `ServiceSuffixMap.InjectURLs` and covered by `apps/portalmap/internal/envmap/payload_test.go` and wrapper integration tests. |
| 52 | Inject services JSON blob | `PORTALMAP_SERVICES_JSON` is controlled by `env.inject_services_json` and emits a package map of `{suffix,port,url}` in `apps/portalmap/internal/envmap/payload.go`; consistency is validated by payload tests and `TestRunWrapperInjectsEnvContract`. |
| 53 | Add env contract tests | Coverage added for workspace discovery, suffix precedence/conflicts, normalization collision behavior, payload contract, and CLI error mapping in `apps/portalmap/internal/config/*_test.go`, `apps/portalmap/internal/envmap/payload_test.go`, and `apps/portalmap/internal/cli/*_test.go`. |
| 54 | Publish integration examples | Root/app script usage, explicit vs config-driven suffix resolution, and sibling env consumption examples are documented in `plans/26030102-portalmap-worktree-port-orchestration/m6-env-integration-examples.md`. |

## Env integration proof

- Package graph discovery behavior: root `workspaces` and `pnpm-workspace.yaml` patterns are merged, deduplicated, and expanded; invalid/escaping patterns are rejected, and unnamed packages fail fast.
- Suffix map build and precedence handling: current service uses resolved suffix source from run resolution, siblings resolve with app-over-root precedence, and duplicate/missing suffixes fail deterministically.
- Normalization and collision detection: normalized env tokens are generated for all services before launch, and collisions abort launch with `ENV_NAME_COLLISION`.
- Injected current-service vars: `PORT`, `PORTALMAP_PREFIX`, `PORTALMAP_SUFFIX` are always set; wrapper also injects `PORTALMAP_REPO_ID` and `PORTALMAP_WORKTREE_ID`.
- Injected sibling vars: `PORT_<SAFE_APP_NAME>` is always set for all resolved services; `URL_<SAFE_APP_NAME>` is set when `env.inject_urls=true`.
- `PORTALMAP_SERVICES_JSON` contract: when `env.inject_services_json=true`, payload is `{"<package>":{"suffix":<int>,"port":<int>,"url":"http://127.0.0.1:<port>"}}`.

Example smoke output (`/tmp/portalmap_m6_env_smoke.json`) for `@portal/web` on prefix `31`:

```text
PORT=3107
PORTALMAP_PREFIX=31
PORTALMAP_SUFFIX=07
PORT_PORTAL_WEB=3107
PORT_PORTAL_API=3101
URL_PORTAL_WEB=http://127.0.0.1:3107
URL_PORTAL_API=http://127.0.0.1:3101
PORTALMAP_SERVICES_JSON={"@portal/api":{"suffix":1,"port":3101,"url":"http://127.0.0.1:3101"},"@portal/web":{"suffix":7,"port":3107,"url":"http://127.0.0.1:3107"}}
```

## Compatibility notes

- Root config metadata shape was extended in backward-compatible form in `apps/portalmap/internal/config/types.go`:
  - optional `navigator.bind_host`
  - optional `env.inject_urls`
  - optional `env.inject_services_json`
- Resolver and metadata behavior remain compatible for existing configs because new fields are optional and default to inject-enabled when unset.
- Navigator resolver/chooser payload shape from M5 was not changed.

## Docs and examples for adoption

- Adoption examples are published in `plans/26030102-portalmap-worktree-port-orchestration/m6-env-integration-examples.md` and cover root scripts, app scripts, explicit suffix mode, config-driven mode, and sibling var consumption.

## Validation evidence

- `go test ./...` (workdir `apps/portalmap`): pass (`ok  github.com/un/portal/apps/portalmap/internal/cli  (cached)`)
- `go test -race ./...` (workdir `apps/portalmap`): pass (`ok  github.com/un/portal/apps/portalmap/internal/cli  (cached)`)
- `go test ./internal/... -run 'Env|Suffix|Normalize|Collision'` (workdir `apps/portalmap`): pass (`ok  github.com/un/portal/apps/portalmap/internal/cli  (cached)`)
- run-wrapper env smoke: pass (`/tmp/portalmap_m6_env_smoke.json` includes `PORT=3107`, `PORT_PORTAL_API=3101`, `PORTALMAP_SERVICES_JSON=...`)
- `python3 -m json.tool plans/26030102-portalmap-worktree-port-orchestration/steps.json >/dev/null`: pass (exit code `0`)
- `git diff --name-only origin/main...HEAD`: captured in `/tmp/portalmap_m6_validation.json`
- `git log --oneline origin/main..HEAD`: captured in `/tmp/portalmap_m6_validation.json`

## Path-scope compliance statement

- `origin/main...HEAD` changed files are only under `apps/portalmap/**` and `plans/26030102-portalmap-worktree-port-orchestration/**`.
- No changed files exist under disallowed paths (`apps/agent-cli/**`, `apps/relay/**`, `apps/web/**`, `packages/control-backend/**`, `packages/protocol/**`).

## Residual risks and M7 follow-ups

1. `doctor` and `status --json` do not yet expose full sibling suffix-map diagnostics (missing suffixes, precedence conflicts, and env-token collisions) outside runtime launch paths.
2. Workspace pattern expansion currently targets standard glob behavior; advanced workspace syntaxes should be added to parser coverage and diagnostics in M7.
3. Hardening suites (crash recovery, bind race stress, cross-repo conflict resilience) remain M7 scope and should include explicit env-contract assertions in failure-path tests.
