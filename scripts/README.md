# Scripts

Developer and CI helper scripts for bootstrapping, checks, and smoke workflows.

- `check-ios-touch.sh`: validates iOS scaffold presence and macOS tool visibility.
- `package-macos.sh`: builds macOS tarball artifacts with launchd startup integration.
- `package-linux.sh`: builds Linux tarball artifacts with systemd service templates.
- `perf-harness.sh`: runs repeatable performance benchmarks for first-connect, warm-idle reuse, and relay throughput.
- `validate-rollback.sh`: runs targeted security/reliability checks plus perf sanity as rollback validation.
- `mock-control-backend.py`: lightweight local mock backend with `/healthz`.
- `dev-up.sh`: single-command local stack bootstrap (`relay + mock backend + web`).
- `dev-smoke.sh`: local smoke workflow for build, lint/typecheck/test, protocol contract tests, and startup checks.
- `control-backend-live-tests.sh`: env-gated live control-backend suite wrapper (`convex` contract + live e2e slices).
- `web-live-smoke-tests.sh`: env-gated web live contract smoke (`@portal/web` live read/write checks).
- `agent-cli-live-integration-tests.sh`: env-gated CLI live integration check for `status --format json` in live backend mode.
- `readiness-probes.sh`: env-gated relay and runtime liveness/readiness checks.
- `auth-provider-rollback-check.sh`: env-gated rollback preflight for auth provider cutover reversions.
- `control-plane-chaos-tests.sh`: deterministic outage/degradation failure-injection checks across runtime, relay, and web surfaces.
- `cross-component-e2e.sh`: deterministic cross-component e2e flow with optional live-lane checks.
- `security-regression-suite.sh`: deterministic security regression suite plus outage/degrade checks.
- `pnpmw.sh`: pnpm wrapper that auto-loads node/pnpm from nvm when PATH is missing them.

`dev-smoke.sh` is also executed in CI by the `foundation-smoke` job.

## Prerequisites

- Go `1.26.x`
- Node.js `22.x` and pnpm
- Python `3.x`
- curl

## Usage

- Start local stack: `./scripts/dev-up.sh`
- Run startup-only check: `./scripts/dev-up.sh --check`
- Run smoke workflow: `./scripts/dev-smoke.sh`
- Run live control-backend suite: `bash scripts/control-backend-live-tests.sh`
- Run web live smoke suite: `bash scripts/web-live-smoke-tests.sh`
- Run CLI live integration suite: `bash scripts/agent-cli-live-integration-tests.sh`
- Run readiness probes (env-gated): `bash scripts/readiness-probes.sh`
- Run auth rollback preflight (env-gated): `AUTH_ROLLBACK_ENABLED=1 bash scripts/auth-provider-rollback-check.sh`
- Run control-plane chaos checks: `bash scripts/control-plane-chaos-tests.sh`
- Run cross-component e2e flow: `bash scripts/cross-component-e2e.sh`
- Run security regression suite: `bash scripts/security-regression-suite.sh`
- Run any pnpm command with auto PATH repair: `bash scripts/pnpmw.sh <pnpm-args>`
- Build macOS packages (with smoke checks): `./scripts/package-macos.sh --version dev --smoke`
- Build Linux packages (with smoke checks): `./scripts/package-linux.sh --version dev --smoke`
- Run perf harness: `./scripts/perf-harness.sh`
- Validate rollback checks: `./scripts/validate-rollback.sh`
