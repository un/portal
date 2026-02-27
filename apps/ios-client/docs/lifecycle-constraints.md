# iOS Lifecycle Constraints

This document captures known operational limits for the iOS client-mode tunnel surface.

## Lifecycle rules

- `foregroundActive`: full session behavior (`on-demand open`, `ACTIVE`, warm-idle reuse).
- `foregroundInactive`: do not accept new opens; keep existing state and wait for active foreground.
- `background` (<= 30s grace with active streams): allow drain and warm-idle handoff only.
- `background` (> 30s): stop keepalive work and require foreground resume for new/continued session work.
- `suspended`: no runtime work; resume by reconnecting on next foreground event.

## Fallback UX guidance

- Show a persistent banner when foreground becomes inactive or backgrounded.
- If background grace expires, show "Reopen app to resume tunnel" status when user returns.
- For suspended outcomes, surface a reconnect-required action and update status timestamp.

## Alignment notes

- Warm-idle reuse is best-effort on iOS and bounded by lifecycle limits.
- Relay/runtime should treat iOS reconnects after suspension as normal fresh connect events.
