# M5 Handoff - Relay service production wiring (steps 47-56)

Date: 2026-02-28
Milestone: `M5`

## Completed scope

- Implemented relay production wiring for control backend, session lifecycle, open/data/close stream endpoints, warm-idle reuse, cleanup scheduling, metrics, audit, and TLS/mTLS.
- Added e2e and load/limit regression coverage for relay lifecycle and denial/revocation behavior.
- Updated M5 relay environment template variables and completed `steps.json` serials `47-56`.

## Handoff artifacts

- Runtime wiring details: `plans/26022801-scaffold-demo-productionization/m5-relay-runtime-wiring.md`
- TLS/mTLS config and behavior: `plans/26022801-scaffold-demo-productionization/m5-relay-tls-mtls-config.md`
- Validation evidence and commands: `plans/26022801-scaffold-demo-productionization/m5-relay-test-evidence.md`

## Risks and downstream notes

- `M6` should consume relay endpoints and error envelopes as already wired; avoid introducing parallel transport contracts.
- `M7` should build alerts and runbook mappings using emitted relay metric names (`relay_*`, `tunnel_policy_deny_total`).
- `M8` can reuse M5 evidence commands as release gates and expand only with cross-component E2E.

M5 complete: yes
ready for integration: yes
