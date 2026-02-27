#!/usr/bin/env bash
set -euo pipefail

BUNDLE_DIR="$(cd "$(dirname "$0")" && pwd)"
PREFIX="${PREFIX:-/usr/local}"
BIN_DEST="${PREFIX}/bin/portal-agent"
LAUNCHD_DIR="${LAUNCHD_DIR:-$HOME/Library/LaunchAgents}"
LOG_DIR="${LOG_DIR:-$HOME/Library/Logs/portal}"

mkdir -p "${PREFIX}/bin" "${LAUNCHD_DIR}" "${LOG_DIR}"
install -m 0755 "${BUNDLE_DIR}/bin/portal-agent" "${BIN_DEST}"

sed -e "s|__REM_BUNDLE_BINARY__|${BIN_DEST}|g" -e "s|__REM_BUNDLE_LOG_DIR__|${LOG_DIR}|g" \
  "${BUNDLE_DIR}/launchd/com.portal.agent-client.plist" > "${LAUNCHD_DIR}/com.portal.agent-client.plist"

sed -e "s|__REM_BUNDLE_BINARY__|${BIN_DEST}|g" -e "s|__REM_BUNDLE_LOG_DIR__|${LOG_DIR}|g" \
  "${BUNDLE_DIR}/launchd/com.portal.agent-server.plist" > "${LAUNCHD_DIR}/com.portal.agent-server.plist"

echo "Installed portal-agent to ${BIN_DEST}"
echo "LaunchAgents written to ${LAUNCHD_DIR}"
echo "Load services with:"
echo "  launchctl load ${LAUNCHD_DIR}/com.portal.agent-client.plist"
echo "  launchctl load ${LAUNCHD_DIR}/com.portal.agent-server.plist"
