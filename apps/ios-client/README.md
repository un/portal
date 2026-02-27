# iOS Client

Home of the Swift iOS client-mode project.

## Scaffold

- Swift package: `apps/ios-client/Package.swift`
- Core module: `TunnelClientCore`
- Includes auth bootstrap coordination, tunnel status view-model, and a basic SwiftUI status card.
- Includes mapping sync coordinator that applies snapshot/upsert/remove events by monotonic revision.
- Includes on-demand tunnel coordinator that transitions `DISCONNECTED -> CONNECTING -> ACTIVE` and reuses warm-idle sessions.
- Includes lifecycle constraint validator and fallback UX guidance for foreground/background/suspended states.

## Lifecycle docs

- `apps/ios-client/docs/lifecycle-constraints.md`

## Quick checks

- `swift test --package-path apps/ios-client`
- `bash scripts/check-ios-touch.sh`
