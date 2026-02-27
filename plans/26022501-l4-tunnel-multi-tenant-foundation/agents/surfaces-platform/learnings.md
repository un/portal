# Surfaces/Platform Learnings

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
