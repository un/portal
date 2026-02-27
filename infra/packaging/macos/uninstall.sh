#!/usr/bin/env bash
set -euo pipefail

PREFIX="${PREFIX:-/usr/local}"
BIN_DEST="${PREFIX}/bin/portal-agent"
LAUNCHD_DIR="${LAUNCHD_DIR:-$HOME/Library/LaunchAgents}"

rm -f "${BIN_DEST}"
rm -f "${LAUNCHD_DIR}/com.portal.agent-client.plist"
rm -f "${LAUNCHD_DIR}/com.portal.agent-server.plist"

echo "Removed portal-agent and launchd manifests"
echo "If services were loaded, unload manually with launchctl."
