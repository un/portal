# Threat Model Addendum (M7)

Date: `2026-03-01`
Scope: production auth, enrollment, diagnostics export, relay/runtime readiness, and web API surfaces introduced or hardened through M4-M7.

## Assets and trust boundaries

- Assets:
  - Access and refresh tokens, bootstrap enrollment tokens, node identities.
  - Runtime/relay control-plane connectivity state and readiness outcomes.
  - Diagnostics bundles and operator-visible error payloads.
- Boundaries:
  - CLI runtime host boundary (`apps/agent-cli`) and local credential store.
  - Relay service boundary (`apps/relay`) and backend health dependencies.
  - Web route boundary (`apps/web/src/app/api/web/*`) and browser-facing API client.
  - Control-backend boundary (`packages/control-backend/*`) for auth, policy, and audit decisions.

## Threats and mitigations

| Surface | Threat | Mitigation | Evidence |
| --- | --- | --- | --- |
| Auth session lifecycle | Access/refresh token leakage in CLI output, diagnostics, or error text | Shared redaction utilities enforce token scrubbing in status/diagnostics/runtime and web/relay error surfaces | `apps/agent-cli/cmd/redaction_test.go`, `apps/web/src/lib/redaction.test.ts`, `apps/relay/internal/relay/service_test.go` |
| Auth provider cutover | Misconfigured provider causes login/enroll outage with unsafe ad hoc rollback | Explicit rollback toggles and preflight script with safe env gating and documented decision path | `infra/ops/readiness/auth-provider-rollback-plan.md`, `scripts/auth-provider-rollback-check.sh` |
| Enrollment bootstrap | Replayed/reused bootstrap material or malformed enroll payload causes identity takeover or drift | One-time enrollment semantics plus typed failure handling and incident triage flow | `plans/26022801-scaffold-demo-productionization/enrollment-lifecycle.md`, `infra/ops/readiness/auth-enroll-incident-playbook.md` |
| Diagnostics export | Sensitive values in bundle payloads and operator artifacts | Redacted-by-default diagnostics output with no unsafe bypass path and schema-level expectations | `plans/26022801-scaffold-demo-productionization/status-diagnostics-schema.md`, `apps/agent-cli/cmd/status_diagnostics_test.go` |
| Relay readiness surface | Backend outage hidden by false-positive readiness | `/readyz` validates backend dependency health, returns 503 on outage, and redacts returned cause text | `apps/relay/internal/relay/service_test.go`, `infra/ops/readiness/probe-runbook.md` |
| Runtime control-plane stream | Outage or replay gaps trigger unsafe fallback mappings or inconsistent recovery | Fail-closed outage behavior, reconnect replay cursor persistence, deterministic recovery tests | `apps/agent-cli/internal/runtime/client_test.go`, `infra/ops/readiness/control-plane-chaos-runbook.md` |
| Web API client boundary | Browser UI falls back to demo/in-memory data after control-plane failures | Typed `WebSurfaceError` responses and outage/recovery tests with no synthetic fallback path | `apps/web/src/lib/web-surface-client.test.ts` |
| Audit event correlation | Inconsistent schema enables partial forensic trails | Shared `audit.event.v1` envelope and canonical reason-code documentation | `infra/ops/observability/audit-schema-v1.md` |

## Residual risks

- Live chaos verification remains env-gated and may be skipped when credentials are unavailable; deterministic local failure-injection lane is required before promotion.
- Human/operator errors during emergency rollback are still possible; follow documented preflight and checklists before toggling provider mode.
- Diagnostics bundles may still contain sensitive topology metadata (hostnames, ports) needed for triage; treat bundles as restricted artifacts.

## Security sign-off

- Status: `approved for M7 scope`
- Recorded by: `security-ops track`
- Date: `2026-03-01`
- Evidence set:
  - `infra/ops/readiness/control-plane-chaos-runbook.md`
  - `infra/ops/readiness/auth-provider-rollback-plan.md`
  - `infra/ops/readiness/auth-enroll-incident-playbook.md`
  - `infra/ops/observability/audit-schema-v1.md`
