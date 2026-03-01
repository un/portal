# M1 Step 1 - Scaffold and Demo Inventory Lock

Date locked: 2026-02-28

This inventory is the frozen source for scaffold/demo replacement work in `26022801-scaffold-demo-productionization`. Any new scaffold item discovered later must be added via explicit plan update before implementation starts.

## Locked Inventory

| ID | File | Current scaffold/demo behavior | Runtime criticality | Owner track | Milestone target |
| --- | --- | --- | --- | --- | --- |
| INV-01 | `apps/agent-cli/cmd/root.go` | `status` and `diagnostics` commands are `stub(...)` handlers and only print scaffold text. | High | `agent-cli-runtime` | M3 (`31-33`) |
| INV-02 | `apps/agent-cli/cmd/root.go` | `DefaultDeps()` wires `auth.NewDemoProvider()`, `enroll.NewDemoProvider()`, and `runtime.StaticControlPlane`. | High | `agent-cli-runtime` | M3-M4 (`22-38`) |
| INV-03 | `apps/agent-cli/internal/auth/provider.go` | `DemoProvider` login start, code exchange, refresh, and validation are static token/state logic (`demo-*`). | High | `agent-cli-runtime` | M3 (`22-26`) |
| INV-04 | `apps/agent-cli/internal/enroll/provider.go` | `DemoProvider` bootstrap exchange accepts one hardcoded token and in-memory one-time tracking. | High | `agent-cli-runtime` | M3 (`27-28`) |
| INV-05 | `apps/agent-cli/internal/runtime/client.go` | `StaticControlPlane` supports snapshot-only static mappings and empty subscription stream. | High | `agent-cli-runtime` | M4 (`35-38`) |
| INV-06 | `apps/relay/internal/relay/service.go` | Service runtime only exposes `/healthz`; no auth/session/open/forward/policy/audit wiring on relay path. | High | `relay-data-plane` | M5 (`47-55`) |
| INV-07 | `apps/web/src/lib/control-plane.ts` | In-memory store drives login/onboarding/policy/monitoring/audit flows; no backend transport. | High | `web-surfaces` | M6 (`57-69`) |
| INV-08 | `packages/control-backend/convex/e2e_test.go` | E2E runs through in-process `FunctionStore`; live backend behavior is not required by default. | Medium | `control-plane-integration` | M2 (`18-21`) |
| INV-09 | `scripts/dev-up.sh` | Local stack starts `scripts/mock-control-backend.py` and relies on mock health endpoint. | Medium | `qa-release` + `control-plane-integration` | M2, M8 (`21`, `80`) |
| INV-10 | `scripts/mock-control-backend.py` | Mock backend provides only `/healthz` and no contract-complete operations. | Medium | `control-plane-integration` | M2 (`10-21`) |

## Scope Lock Rules

1. A milestone step may not claim completion if it leaves any `INV-*` item unchanged in a runtime-critical path for that step.
2. Temporary preview-only demo code is allowed only when isolated from production paths and clearly labeled in docs/tests.
3. New scaffold paths discovered during implementation require:
   - a plan diff adding a new `INV-*` row,
   - owner track assignment,
   - milestone mapping update in `steps.json` if dependency order changes.

## Ownership Handshake

- `architecture-foundation` owns this inventory document and change control for M1.
- Track owners for implementation are fixed by `Owner track` column above.
- Dispute resolution path: open a note in `plans/26022801-scaffold-demo-productionization/agents/README.md` and reference `INV-*` IDs.
