#!/usr/bin/env bash
set -euo pipefail

PREFIX="${PREFIX:-/usr/local}"
BIN_DEST="${PREFIX}/bin/remcode-agent"
LAUNCHD_DIR="${LAUNCHD_DIR:-$HOME/Library/LaunchAgents}"

rm -f "${BIN_DEST}"
rm -f "${LAUNCHD_DIR}/com.remcode.agent-client.plist"
rm -f "${LAUNCHD_DIR}/com.remcode.agent-server.plist"

echo "Removed remcode-agent and launchd manifests"
echo "If services were loaded, unload manually with launchctl."
