# Agent Runtime Learnings

Track scope: CLI commands, client/server runtime, bind manager, on-demand connect, warm idle, and reconnect behavior.

Prepend new entries at the top.

## 2026-02-26 - CLI skeleton stays dependency-light

- Context: Step 39 required command parsing/help scaffolding before runtime logic exists.
- Learning: A small internal command router keeps command shape stable without early third-party CLI dependencies.
- Action taken: Added `agent` root command with `login`, `enroll`, `run-client`, `run-server`, `status`, and `diagnostics` stubs plus parse/help tests.
- Needs cross-track share: no
- Follow-up: Replace stubs incrementally while preserving command usage strings.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
