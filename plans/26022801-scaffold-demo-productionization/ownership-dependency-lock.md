# M1 Step 9 - Ownership and Dependency Lock

Date locked: 2026-02-28
Lock version: `dep-lock-v1`

This file freezes milestone dependency edges and owner responsibilities so tracks can execute in parallel without contract drift.

## Milestone Dependency Graph (Locked)

| Milestone | Depends on | Why dependency exists |
| --- | --- | --- |
| `M1` Inventory and contract lock | none | Baseline inventory/contracts are prerequisite for all implementation tracks. |
| `M2` Control-backend production path | `M1` | Requires env/API/error contract lock before adapter/live wiring. |
| `M3` CLI auth/enroll/command productionization | `M1`, `M2` | CLI auth/enroll depends on backend contracts and live adapter behavior. |
| `M4` Runtime production wiring | `M2`, `M3` | Runtime loop needs both backend adapter stability and CLI auth/enroll artifacts. |
| `M5` Relay service production wiring | `M2`, `M4` | Relay relies on backend contracts and runtime behavior (revocation/drain semantics). |
| `M6` Web surface production integration | `M2`, `M3` | Web API facade depends on backend contracts and auth/session lifecycle rules. |
| `M7` Security/observability/ops hardening | `M4`, `M5`, `M6` | Hardening requires implemented runtime/relay/web behavior. |
| `M8` QA/release/rollout | `M7` | Final gates require hardened behavior and observability readiness. |

## M1 Contract Artifact Ownership

| Artifact | Primary owner | Required consumers |
| --- | --- | --- |
| `scaffold-inventory.md` | `architecture-foundation` | all tracks |
| `production-acceptance-matrix.md` | `architecture-foundation` + `qa-release` | all tracks |
| `environment-contract.md` | `architecture-foundation` + `security-ops` | `M2-M8` |
| `web-cli-api-contract.md` | `architecture-foundation` + `control-plane-integration` | `agent-cli-runtime`, `web-surfaces`, `relay-data-plane` |
| `auth-session-lifecycle.md` | `agent-cli-runtime` + `web-surfaces` | `M3`, `M4`, `M6`, `M7` |
| `enrollment-lifecycle.md` | `agent-cli-runtime` + `control-plane-integration` | `M3`, `M6`, `M7` |
| `status-diagnostics-schema.md` | `agent-cli-runtime` + `qa-release` + `security-ops` | `M3`, `M7`, `M8` |
| `integration-test-tiers.md` | `qa-release` | all tracks |
| `ownership-dependency-lock.md` | `architecture-foundation` | all tracks |

## Parallel Execution Map (Post-M1)

| Parallel lane | Start condition | Blocked by | Unblocks |
| --- | --- | --- | --- |
| `M2 control-plane-integration` | M1 complete | none | `M3`, `M4`, `M6` |
| `M3 agent-cli auth/enroll/commands` | M2 API+env contracts implemented | `M2` | `M4`, `M6`, `M8` |
| `M6 web integration` | M2 backend + M3 session semantics available | `M2`, `M3` | `M7`, `M8` |
| `M4 runtime production wiring` | M2 adapter + M3 session/enroll artifacts | `M2`, `M3` | `M5`, `M7`, `M8` |
| `M5 relay production wiring` | M2 adapter + M4 runtime revocation/drain contract | `M2`, `M4` | `M7`, `M8` |
| `M7 security/ops hardening` | runtime+relay+web productionized | `M4`, `M5`, `M6` | `M8` |
| `M8 QA/release` | M7 gates in place | `M7` | rollout readiness |

## Change Control Rules

1. Dependency edges above are authoritative; no track may bypass declared blockers without plan update.
2. Contract files produced in M1 are immutable unless changed by explicit PR referencing impacted milestones.
3. If a contract change impacts another track, owner must prepend both local and shared learning entries.
4. `steps.json` remains the source of truth for completion state and must match this lock.

## Decision Log

- Approved baseline: `M1` must complete all steps `1-9` before implementation milestones are marked in progress.
- Approved parallelization: `M2` begins first; downstream tracks start only when dependency start conditions above are satisfied.
