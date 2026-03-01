# M4 Handoff - Runtime production wiring (steps 35-46)

Date: 2026-02-28
Milestone: `M4`

## Completed scope

- Replaced default static runtime control-plane wiring with backend adapter wiring in `DefaultDeps`.
- Added deterministic runtime bootstrap chain updates for client/server preflight and runtime scope wiring.
- Added durable cursor persistence (`agent/runtime-cursor`) and reconnect replay behavior with replay-only tests.
- Wired revocation-driven client/server drain loops and finalized shutdown drain sequencing.
- Added runtime health persistence (`agent/runtime-health`) and surfaced it through `status` and `diagnostics` without schema-breaking changes.
- Added config-driven bind conflict policy, discovery publish loop, and lease renewal scheduler wiring.
- Added deterministic soak tests and published soak report (`m4-runtime-soak-report.md`).

## Validation summary

- `go test ./apps/agent-cli/internal/runtime ./apps/agent-cli/cmd` -> PASS
- `go test ./apps/agent-cli/internal/runtime -run 'TestRuntimeSoakReconnectStormDeterministic|TestRuntimeSoakRevocationBurstDeterministic|TestRuntimeSoakRepeatedDrainCycles' -v` -> PASS
- `python3 -m json.tool plans/26022801-scaffold-demo-productionization/steps.json >/dev/null` -> PASS

## Risks and open items for downstream milestones

- `M5` should reuse persisted runtime health/cursor state and avoid introducing duplicate relay/runtime health models.
- `M6` should treat `agent.status.v1` and `agent.diagnostics.v1` as additive-only; runtime health fields were extended without removing existing fields.
- `M7` should hook lease/revocation health signals into alerts/runbooks; current counters are persisted but not yet wired to external telemetry exporters.

ready for integration: yes
