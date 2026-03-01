# M7 Handoff - Security, observability, and ops hardening (steps 70-79)

Date: 2026-03-01
Milestone: `M7`
Branch/worktree: `opencode/sunny-canyon`

## Scope and status audit

- `steps.json` serials `70-79` are `completed=true`.
- Completion-toggle diff audit versus `main` confirms only serials `70-79` changed completion state.
- No completion toggles occurred outside M7 scope (`outside_70_79=[]`).
- M7 changed files are scoped to secret guidance, redaction, audit envelope alignment, readiness probes, observability docs, incident/rollback runbooks, chaos testing, threat modeling, and M7 metadata.

## Objective-by-objective quality audit (steps 70-79)

- Step 70 (`Harden secret management`) - PASS
  - Secret classes, rotation guidance, and no-plaintext rules documented in `infra/secrets-guidance.md`.
  - Env templates aligned with live/mock control-backend and live-smoke variables: `apps/agent-cli/.env.example`, `apps/relay/.env.example`, `apps/web/.env.example`.
  - Contract sync preserved in `plans/26022801-scaffold-demo-productionization/environment-contract.md`.

- Step 71 (`Add token redaction guards`) - PASS
  - Shared redaction logic enforced in CLI and web: `apps/agent-cli/cmd/redaction.go`, `apps/web/src/lib/redaction.ts`.
  - Diagnostics keeps redaction mandatory even when `--unsafe-no-redact` is supplied: `apps/agent-cli/cmd/diagnostics.go`.
  - Coverage exists for token masking and diagnostics behavior: `apps/agent-cli/cmd/redaction_test.go`, `apps/agent-cli/cmd/status_diagnostics_test.go`, `apps/web/src/lib/redaction.test.ts`, `apps/relay/internal/relay/observability_test.go`.

- Step 72 (`Align audit event schema`) - PASS
  - Shared schema documented in `infra/ops/observability/audit-schema-v1.md`.
  - Runtime and relay emit `audit.event.v1` envelope fields (`schema_version`, `component`, `topic`, `reason`) in `apps/agent-cli/internal/runtime/revocation_watcher.go` and `apps/relay/internal/relay/audit.go`/`apps/relay/internal/relay/service.go`.
  - Web audit types include additive envelope compatibility in `apps/web/src/lib/control-api.ts`.

- Step 73 (`Add readiness probes`) - PASS
  - Relay `/livez` + `/readyz` implemented with backend dependency checks and redacted readiness errors in `apps/relay/internal/relay/service.go`.
  - CLI probe command implemented in `apps/agent-cli/cmd/probe.go` and wired through status checks.
  - Probe ops docs and wrapper script are present in `infra/ops/readiness/probe-runbook.md` and `scripts/readiness-probes.sh`.

- Step 74 (`Expand dashboards`) - PASS
  - Dashboard now covers auth failures, reconnect churn, drain activity, subscription lag, and diagnostics health: `infra/ops/observability/dashboard-l4-tunnel.md`.
  - Metric naming expectations aligned in `infra/ops/observability/metrics-contract.md`.

- Step 75 (`Expand alert rules`) - PASS
  - Alerts added for auth-failure spikes, subscription lag, drain storms, and diagnostics failures in `infra/ops/observability/alerts-prometheus.yml`.
  - Triage mapping and rollback references aligned in `infra/ops/observability/runbook.md`.

- Step 76 (`Add auth and enroll incident playbook`) - PASS
  - Symptom-to-action map, triage/recovery steps, and escalation criteria documented in `infra/ops/readiness/auth-enroll-incident-playbook.md`.

- Step 77 (`Define auth provider rollback plan`) - PASS
  - Rollback triggers, preconditions, execution, and safety rules documented in `infra/ops/readiness/auth-provider-rollback-plan.md`.
  - Scriptable preflight with env-gated behavior implemented in `scripts/auth-provider-rollback-check.sh`.

- Step 78 (`Run control-plane outage chaos tests`) - PASS
  - Deterministic failure-injection wrapper exists in `scripts/control-plane-chaos-tests.sh` and is documented in `infra/ops/readiness/control-plane-chaos-runbook.md`.
  - Runtime fail-closed outage, relay readiness degradation, and web outage/recovery checks are covered in:
    - `apps/agent-cli/internal/runtime/client_test.go`
    - `apps/relay/internal/relay/service_test.go`
    - `apps/web/src/lib/web-surface-client.test.ts`

- Step 79 (`Publish threat model addendum`) - PASS
  - Threats, mitigations, evidence, residual risks, and sign-off are documented in `infra/ops/readiness/threat-model-addendum.md`.
  - Readiness references updated in `infra/ops/readiness/production-readiness-checklist.md` and `infra/README.md`.

## Security and operations checks

- No plaintext secret output paths were found in M7 runtime/relay/web code paths; secret-like fixtures remain only in tests that assert redaction behavior.
- Redaction behavior remains deterministic and test-covered across CLI (`status`/`diagnostics`), relay observability, and web error handling.
- Observability naming remains aligned with contracts (`relay_*`, `tunnel_*`, `agent_diagnostics_bundle_total`) per `infra/ops/observability/metrics-contract.md`.
- Runbooks reference current executable commands and existing paths (`scripts/*`, `infra/ops/readiness/*`, probe commands).

## Files changed (M7)

### Code and env templates

- `apps/agent-cli/.env.example`
- `apps/agent-cli/cmd/diagnostics.go`
- `apps/agent-cli/cmd/probe.go`
- `apps/agent-cli/cmd/redaction.go`
- `apps/agent-cli/cmd/root.go`
- `apps/agent-cli/cmd/status.go`
- `apps/agent-cli/internal/runtime/client.go`
- `apps/agent-cli/internal/runtime/revocation_watcher.go`
- `apps/agent-cli/internal/runtime/server.go`
- `apps/relay/.env.example`
- `apps/relay/internal/relay/audit.go`
- `apps/relay/internal/relay/observability.go`
- `apps/relay/internal/relay/service.go`
- `apps/web/.env.example`
- `apps/web/src/app/api/web/_shared.ts`
- `apps/web/src/lib/control-api.ts`
- `apps/web/src/lib/redaction.ts`
- `apps/web/src/lib/web-surface-client.ts`

### Tests

- `apps/agent-cli/cmd/redaction_test.go`
- `apps/agent-cli/cmd/status_diagnostics_test.go`
- `apps/agent-cli/internal/runtime/client_test.go`
- `apps/agent-cli/internal/runtime/revocation_watcher_test.go`
- `apps/relay/internal/relay/observability_test.go`
- `apps/relay/internal/relay/service_audit_emitter_test.go`
- `apps/relay/internal/relay/service_test.go`
- `apps/web/src/lib/redaction.test.ts`
- `apps/web/src/lib/web-surface-client.test.ts`

### Docs, ops, plans, and scripts

- `infra/secrets-guidance.md`
- `infra/README.md`
- `infra/ops/observability/audit-schema-v1.md`
- `infra/ops/observability/dashboard-l4-tunnel.md`
- `infra/ops/observability/alerts-prometheus.yml`
- `infra/ops/observability/metrics-contract.md`
- `infra/ops/observability/runbook.md`
- `infra/ops/readiness/probe-runbook.md`
- `infra/ops/readiness/auth-enroll-incident-playbook.md`
- `infra/ops/readiness/auth-provider-rollback-plan.md`
- `infra/ops/readiness/control-plane-chaos-runbook.md`
- `infra/ops/readiness/threat-model-addendum.md`
- `infra/ops/readiness/production-readiness-checklist.md`
- `infra/ops/rollout/canary-rollout-plan.md`
- `scripts/readiness-probes.sh`
- `scripts/auth-provider-rollback-check.sh`
- `scripts/control-plane-chaos-tests.sh`
- `scripts/README.md`
- `plans/26022801-scaffold-demo-productionization/environment-contract.md`
- `plans/26022801-scaffold-demo-productionization/status-diagnostics-schema.md`
- `plans/26022801-scaffold-demo-productionization/steps.json`
- `plans/26022801-scaffold-demo-productionization/agents/security-ops/learnings.md`
- `plans/26022801-scaffold-demo-productionization/learnings.md`

## Validation commands and outcomes

- `python3 -m json.tool plans/26022801-scaffold-demo-productionization/steps.json >/dev/null` -> PASS
- Python completion-scope audit (`main` vs `HEAD`) -> PASS (`changed_serials=[70..79]`, `outside_70_79=[]`, `all_70_79_true=True`)
- `go test ./apps/agent-cli/cmd -run 'TestDiagnosticsJSONRedactsSecretsByDefault|TestDiagnosticsUnsafeNoRedactStillMasksTokens|TestProbeReadinessPassesWithHealthyDeps|TestProbeReadinessFailsWhenControlBackendMissing|TestProbeLivenessAlwaysReturnsOK' -count=1` -> PASS
- `go test ./apps/agent-cli/internal/runtime -run 'TestClientRuntimeFailsWhenControlPlaneUnavailable|TestRevocationWatcherAuditsRevokeAndPolicyDrain' -count=1` -> PASS
- `go test ./apps/relay/internal/relay -run 'TestServiceReadyzReportsBackendOutage|TestInMemoryObserverRedactsTokenLikeErrorMessage|TestAuditEmitterCapturesPolicyDenyReason|TestAuditEmitterCapturesOpenAndCloseLifecycle' -count=1` -> PASS
- `go run ./apps/agent-cli probe --type liveness && go run ./apps/agent-cli probe --type readiness` -> PASS
- `bash scripts/control-plane-chaos-tests.sh` -> PASS (runtime + relay + web outage/recovery checks)
- `bash scripts/readiness-probes.sh` (without probe env) -> PASS (safe `SKIP` for relay/runtime lanes)
- `bash scripts/control-backend-live-tests.sh` (without live env) -> PASS (safe `SKIP`)
- `bash scripts/web-live-smoke-tests.sh` (without live env) -> PASS (safe `SKIP`)
- `bash scripts/auth-provider-rollback-check.sh` (without rollback toggle) -> PASS (safe `SKIP`)
- `ruby -e "require 'yaml'; YAML.load_file('infra/ops/observability/alerts-prometheus.yml'); puts 'yaml-ok'"` -> PASS
- `bash scripts/pnpmw.sh --filter @portal/web test -- src/lib/redaction.test.ts src/lib/web-surface-client.test.ts` -> PASS
- `git status --short` -> PASS (clean tree, no unrelated generated artifacts)

## Redaction and secret-safety summary

- CLI diagnostics/status sanitize endpoint query strings and never print raw access/refresh/control tokens.
- `--unsafe-no-redact` is explicitly ignored with warning telemetry, preventing accidental plaintext output.
- Relay readiness and observer error paths redact token-like substrings before surfacing errors.
- Web API boundary redacts sensitive token-like content from surfaced operator errors.

## Chaos test summary and findings

- Outage injection confirms runtime fails closed on hard control-plane outage (`no fallback mapping apply`).
- Relay `/readyz` returns `503` with redacted outage reason during backend health failure.
- Web surface client returns typed `WebSurfaceError` on outage and succeeds on next healthy response (deterministic recovery).
- No unsafe fallback to demo/in-memory paths observed in tested outage scenarios.

## Key design decisions

- Keep redaction mandatory across all operator surfaces, including deprecated/unsafe flags.
- Use one shared audit envelope (`audit.event.v1`) with additive optional fields across runtime/relay/web.
- Keep operational checks scriptable and env-gated by default to preserve deterministic non-secret CI lanes.
- Separate deterministic local chaos lane from optional live-gated lanes.

## Risks and open items for M8

- Add `scripts/control-plane-chaos-tests.sh` to an explicit env-aware CI/release lane so outage regressions are continuously enforced.
- Consider adding a dedicated alert/rule lint step in CI (for example, `promtool`) to formalize observability config validation.
- Keep web live smoke and control-backend live suites restricted to trusted secret-bearing lanes with existing safe-skip defaults in non-secret lanes.

ready for integration: yes
