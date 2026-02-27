# macOS Packaging

This folder contains startup integration templates used by `scripts/package-macos.sh`.

- `launchd/com.remcode.agent-client.plist`: launch agent template for client mode.
- `launchd/com.remcode.agent-server.plist`: launch agent template for server mode.

Both templates use placeholders replaced by the install script inside packaged artifacts:

- `__REM_BUNDLE_BINARY__`
- `__REM_BUNDLE_LOG_DIR__`
