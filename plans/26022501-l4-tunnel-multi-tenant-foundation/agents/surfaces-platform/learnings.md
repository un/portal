# Surfaces/Platform Learnings

## 2026-02-26 - Step 77 Linux packaging reaches service-template parity

- Context: Added Linux packaging outputs for future rollout parity with macOS.
- Learning: Keeping install-script placeholders and startup template conventions aligned across launchd/systemd reduces operator confusion and eases cross-platform rollout docs.
- Action taken: Added Linux package templates plus `scripts/package-linux.sh` with smoke checks for install/uninstall and unit-file generation.
- Needs cross-track share: no
- Follow-up: Wire both packaging scripts into release automation once milestone M8 rollout tooling starts.

## 2026-02-26 - Step 76 macOS packaging adds launchd startup integration

- Context: Added reproducible packaging workflow for macOS CLI distribution.
- Learning: Packaging install scripts should template launchd manifests at install time so custom prefix and log directories stay deterministic across operator environments.
- Action taken: Added macOS package templates and `scripts/package-macos.sh` with smoke validation for install/uninstall and launchd manifest generation.
- Needs cross-track share: no
- Follow-up: Mirror service-template conventions in Linux packaging to reduce deployment drift.

## 2026-02-26 - Step 75 lifecycle constraints codified for iOS client mode

- Context: Added lifecycle validation and docs for foreground/background/suspended behavior.
- Learning: iOS sessions should treat background execution as a short drain window rather than an always-on mode, with explicit reconnect UX once budget is exceeded.
- Action taken: Added `LifecycleConstraintValidator`, lifecycle unit tests, and `docs/lifecycle-constraints.md` fallback guidance.
- Needs cross-track share: yes
- Follow-up: Keep runtime reconnect telemetry aware of lifecycle-triggered reconnect vs transport failure reconnect.

## 2026-02-26 - Step 74 on-demand tunnel state machine with warm-idle reuse

- Context: Implemented iOS client on-demand connection lifecycle for local stream opens and closes.
- Learning: Per-route session context with explicit transition traces keeps `DISCONNECTED -> CONNECTING -> ACTIVE` behavior testable while enabling warm-idle reuse decisions by elapsed time.
- Action taken: Added `OnDemandTunnelCoordinator` and tests for first connect, warm-idle reuse, and post-expiry reconnect behavior.
- Needs cross-track share: yes
- Follow-up: Keep warm-idle window values aligned with relay/runtime defaults to avoid mismatched reuse expectations.

## 2026-02-26 - Step 73 iOS mapping sync coordinator now honors revision order

- Context: Implemented control-driven mapping sync and local preparation state for iOS client mode.
- Learning: Treating mapping updates as monotonic revisions (snapshot/upsert/remove) gives deterministic listener/session prep and prevents stale replay from corrupting local bind state.
- Action taken: Added `MappingSyncCoordinator` with route-keyed prepared state and tests for revision ordering, policy transitions, and stale-event rejection.
- Needs cross-track share: yes
- Follow-up: Keep Convex/mobile subscription payloads revisioned so stale updates can be dropped safely.

## 2026-02-26 - Step 72 iOS client scaffold with buildable package

- Context: Introduced first iOS surface artifacts for auth bootstrap and session status.
- Learning: A Swift package scaffold provides fast CI signal (`swift test`) while still hosting iOS UI primitives behind `canImport(SwiftUI)` gates.
- Action taken: Added `TunnelClientCore` package targets, bootstrap coordinator + status view model, SwiftUI status card, and upgraded `check-ios-touch.sh` to validate package build.
- Needs cross-track share: no
- Follow-up: Layer mapping sync and on-demand lifecycle logic onto this core module.

## 2026-02-26 - Step 71 admin workflow integration tests

- Context: Added integration-level workflow coverage for the operator control panel domain model.
- Learning: Revocation actions should immediately move matching active-port rows to `draining` in UI state so operators can verify shutdown propagation before runtime catches up.
- Action taken: Added `admin-workflows.integration.test.ts` for auth -> policy update -> revocation path and extended store revocation semantics.
- Needs cross-track share: yes
- Follow-up: Align runtime and relay UX hints around `draining` status after revocation events.

## 2026-02-26 - Step 70 policy and monitoring surfaces

- Context: Added operator pages for mapping policy edits and observability state review.
- Learning: Reusing canonical mapping-key upserts for both policy and active-port records keeps UI state deterministic and minimizes drift with relay/runtime expectations.
- Action taken: Extended web control-plane store with policy, active-port, and audit-event APIs; added `/policies` and `/monitoring` routes with focused unit tests.
- Needs cross-track share: no
- Follow-up: Build integration tests for auth -> policy update -> revocation admin workflows in one pass.

## 2026-02-26 - Step 69 auth and onboarding preview flows

- Context: Added initial operator-facing web surfaces for login, network creation, and node enrollment handoff.
- Learning: A deterministic in-memory control-plane store provides stable UX previews and unlocks integration-style admin tests without backend coupling.
- Action taken: Implemented `apps/web` auth/onboarding routes plus store tests covering login failure and full onboarding sequence.
- Needs cross-track share: no
- Follow-up: Extend the same store with policy, active-port, and audit state for monitoring pages.

Track scope: web control panel, iOS client mode, packaging, and rollout tooling.

Prepend new entries at the top.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
