# M8 Integration Handoff - Portalmap Worktree Port Orchestration

Date: 2026-03-03
Branch: `testing-release` worktree branch

## Commit hashes to integrate (oldest to newest)

1. `PENDING_COMMIT_HASH` - chore: finalize portalmap release docs and validation package

## Milestone and steps status

- Milestone scope: `M8` (`step_range`: 64-72)
- `steps.json` status:
  - Steps `64-70`: `completed=true`
  - Step `71`: `completed=false` (publish dry run blocked by missing npm runtime in this environment)
  - Step `72`: `completed=true` (decision package finalized with explicit no-go)
  - Steps outside `64-72`: unchanged

## Step evidence (64-72)

| Step | Name | Evidence |
| --- | --- | --- |
| 64 | Finalize package scaffold quality | Added release scaffold docs and structure under `apps/portalmap` (`README.md`, `docs/*`, `Makefile`, `scripts/release-dry-run.sh`) and created npm wrapper scaffold under `packages/portalmap-npm` (`package.json`, `bin/portalmap.js`, `scripts/build-go-binary.mjs`, `README.md`). |
| 65 | Finalize build/test scripts | Added deterministic build/test command surface in `apps/portalmap/Makefile` and release dry-run orchestration script `apps/portalmap/scripts/release-dry-run.sh`; npm wrapper has `build`, `prepack`, and `pack:local` scripts. |
| 66 | Write user quickstart | Added onboarding guide `apps/portalmap/docs/quickstart.md` with install modes, minimal config, app/root invocation examples, and first-run troubleshooting. |
| 67 | Write config reference | Added full config contract `apps/portalmap/docs/config-reference.md` covering root/app config fields, defaults, validation, precedence, and diagnostics surfaces. |
| 68 | Write operations runbook | Added operations playbook `apps/portalmap/docs/operations-runbook.md` for `status`, `doctor`, `gc`, repair flows, and error-code remediation paths. |
| 69 | Validate sample monorepo adoption flow | Added deterministic adoption test `apps/portalmap/internal/cli/adoption_flow_test.go` and root-invocation suffix inference fix in `apps/portalmap/internal/cli/run_wrapper.go`; validated via `go test ./internal/cli -run TestMonorepoAdoptionRootAndAppInvocationDeterministicPorts -v` (pass). |
| 70 | Run full regression suite and archive evidence | Executed `go test ./...` and `go test -race ./...` from `apps/portalmap` (pass); command transcripts archived in `/tmp/portalmap_m8_validation.json`. |
| 71 | Perform publish dry run | Go binary dry run succeeded via `go build -trimpath -o /tmp/portalmap-m8-build/portalmap ./cmd/portalmap`; npm pack/local install smoke could not run because `npm`/`node` are unavailable in this environment (`FileNotFoundError: [Errno 2] No such file or directory: 'npm'`). |
| 72 | Finalize release checklist and decision package | Release readiness package completed in this handoff with evidence-linked no-go recommendation due incomplete npm publish dry-run gate. |

## Regression summary

Validation artifact: `/tmp/portalmap_m8_validation.json`

- `go test ./...` (workdir `apps/portalmap`): pass
- `go test -race ./...` (workdir `apps/portalmap`): pass
- `go run ./cmd/portalmap --help` (workdir `apps/portalmap`): pass
- `go test ./internal/cli -run TestMonorepoAdoptionRootAndAppInvocationDeterministicPorts -v`: pass

## Packaging and publish dry-run summary

- Go binary packaging dry run: pass
  - command: `go build -trimpath -o /tmp/portalmap-m8-build/portalmap ./cmd/portalmap`
- npm wrapper dry run: blocked
  - attempted command: `npm pack --json` in `packages/portalmap-npm`
  - result: failed before execution (`npm` not installed in environment)

## Required command evidence snapshot

- `python3 -m json.tool plans/26030102-portalmap-worktree-port-orchestration/steps.json >/dev/null`: pass (captured via artifact runner)
- `git diff --name-only origin/main...HEAD`: pending final capture after commit
- `git log --oneline origin/main..HEAD`: pending final capture after commit

## Final release recommendation

Recommendation: **NO-GO** for publish until npm dry-run gate is executed successfully in a Node/npm-enabled release environment.

Remaining risks:

1. npm publish artifact integrity (`npm pack`, local install, and `portalmap --help` smoke from tarball) is not validated in current environment.
2. wrapper script logic is implemented but unverified against real npm lifecycle hooks due missing Node toolchain.
3. release checklist should be re-run in CI/release workstation with Node/npm to close step 71 and flip recommendation to go.
