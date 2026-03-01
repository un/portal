# M1 Step 2 - Production Acceptance Matrix

Date locked: 2026-02-28

This matrix defines the measurable done-state for replacing scaffold/demo behavior. Each acceptance item must be backed by an executable command or explicit artifact.

## Acceptance Matrix

| Surface | Acceptance requirement | Evidence command/artifact | Owner track |
| --- | --- | --- | --- |
| CLI auth (`login`) | Browser/device login start + code exchange + session validation persist a non-demo session bundle; expired access token path refreshes once and retries validation. | `go test ./apps/agent-cli/cmd -run 'TestLoginHandler'` and `go test ./apps/agent-cli/internal/auth/...` | `agent-cli-runtime` |
| CLI enroll (`enroll`) | Bootstrap token exchange is backend-backed, one-time, and persists node identity with deterministic error messages for invalid/reused tokens. | `go test ./apps/agent-cli/cmd -run 'TestEnrollHandler'` and `go test ./apps/agent-cli/internal/enroll/...` | `agent-cli-runtime` |
| CLI runtime startup (`run-client`, `run-server`) | Startup preflight verifies required persisted identity/session and backend reachability before long-running loops start. | `go test ./apps/agent-cli/cmd -run 'TestRunClientHandler|TestRunServerHandler'` and runtime preflight tests in `apps/agent-cli/internal/runtime` | `agent-cli-runtime` |
| CLI status output | `agent status` returns stable human and JSON outputs that include auth, backend, mapping, and reconnect posture using versioned JSON schema. | Golden tests in M8 step 82 and schema doc `status-diagnostics-schema.md` | `agent-cli-runtime` + `qa-release` |
| CLI diagnostics output | `agent diagnostics` exports deterministic bundle manifest with redacted secrets and runtime triage fields. | Integration/golden tests in M3+M8 and schema doc `status-diagnostics-schema.md` | `agent-cli-runtime` + `security-ops` + `qa-release` |
| Runtime control-plane wiring | Production path defaults to adapter-backed control backend; static fallback cannot be selected implicitly in production modes. | `go test ./apps/agent-cli/internal/runtime/...` and config/wiring tests in M2/M4 | `agent-cli-runtime` + `control-plane-integration` |
| Control backend live mode | Configurable live backend client path supports auth/query/mutation/subscription with typed error mapping and reconnect replay behavior. | `go test ./packages/control-backend/...` plus env-gated live harness in M2 steps `18-20` | `control-plane-integration` |
| Relay production path | Relay service wires auth/session/open/forward/lease/audit/metrics endpoints; health-only shell is removed from critical path. | `go test ./apps/relay/...` including open/forward/revocation suites; metrics contract check against `infra/ops/observability/metrics-contract.md` | `relay-data-plane` |
| Web production integration | Web login/onboarding/policy/monitoring/audit flows use backend API facade (no runtime import of in-memory store for prod routes). | `pnpm test --filter @portal/web` and static import checks in M6 step 69 | `web-surfaces` |
| Security and redaction | No access/refresh/bootstrap/control tokens leak in default logs, status JSON, diagnostics bundle, or audit payloads. | redaction tests (M7 step 71), diagnostics secret scan checks, and runbook/contract updates | `security-ops` |
| CI baseline | Default PR CI validates Go, web, iOS touch, and foundation smoke without requiring live secrets. | `.github/workflows/ci.yml` jobs green | `qa-release` |
| Optional live gate | Trusted/manual live-backend gate validates non-demo wiring against real backend credentials and reports ownership on failure. | M8 step 80 workflow output + test logs | `qa-release` + `control-plane-integration` |

## Global Exit Gates

1. `No demo providers in production path`: runtime-critical constructors and route handlers must not directly instantiate demo providers for production mode.
2. `Contract fidelity`: API/error/session/enrollment/status contracts in M1 docs are referenced by tests before M8 sign-off.
3. `Observability minimum`: metrics and audit reason codes needed by on-call docs are emitted in production mode.
4. `Rollback readiness`: rollback validation command (`scripts/validate-rollback.sh`) remains green after productionization changes.

## Evidence Collection Format

Each track closes its milestone with one evidence entry containing:

- commit SHA(s),
- command output snippet (or CI run URL),
- explicit reference to acceptance row(s) above,
- unresolved risk list (empty if none).
