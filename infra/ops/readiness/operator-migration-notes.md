# Operator Migration Notes (M8/Step89)

This guide summarizes operator-visible changes as scaffold/demo behavior is replaced by production wiring.

## What changed

1. `agent status` and `agent diagnostics` are now production-backed and schema-versioned (`agent.status.v1`, `agent.diagnostics.v1`).
2. Readiness/liveness checks are explicit (`agent probe --type liveness|readiness`, relay `/livez` and `/readyz`).
3. Live verification is split into env-gated wrappers:
   - `bash scripts/control-backend-live-tests.sh`
   - `bash scripts/agent-cli-live-integration-tests.sh`
   - `bash scripts/web-live-smoke-tests.sh`
4. Security and outage checks have dedicated release gates:
   - `bash scripts/security-regression-suite.sh`
   - `bash scripts/control-plane-chaos-tests.sh`

## Migration command map

- Previous ad hoc release checks -> `bash scripts/cross-component-e2e.sh`
- Previous manual rollback confidence checks -> `bash scripts/validate-rollback.sh`
- Previous one-off diagnostics output checks ->
  `go test ./apps/agent-cli/cmd -run 'TestStatusDiagnosticsGoldenOutputs|TestStatusJSONCompatibilityRequiredPaths|TestDiagnosticsJSONCompatibilityRequiredPaths' -count=1`

## Failure mode updates

- Missing live env/secrets no longer fail release scripts by default; they return explicit safe `SKIP` messages.
- CLI diagnostics redaction is mandatory, including when `--unsafe-no-redact` is supplied.
- Compatibility tests enforce additive-only machine output for `v1` schemas.

## Troubleshooting pointers

- Auth/enroll incidents: `infra/ops/readiness/auth-enroll-incident-playbook.md`
- Auth provider rollback: `infra/ops/readiness/auth-provider-rollback-plan.md`
- Readiness probe troubleshooting: `infra/ops/readiness/probe-runbook.md`
- Outage validation: `infra/ops/readiness/control-plane-chaos-runbook.md`
- Rollback validation evidence: `infra/ops/readiness/rollback-validation.md`
