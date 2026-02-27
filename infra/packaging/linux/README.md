# Linux Packaging

This folder contains Linux service templates used by `scripts/package-linux.sh`.

- `systemd/remcode-agent-client.service`: systemd unit template for client mode.
- `systemd/remcode-agent-server.service`: systemd unit template for server mode.

Placeholders replaced by package install script:

- `__REM_BUNDLE_BINARY__`
- `__REM_BUNDLE_USER__`
