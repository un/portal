#!/usr/bin/env bash
set -euo pipefail

BUNDLE_DIR="$(cd "$(dirname "$0")" && pwd)"
PREFIX="${PREFIX:-/usr/local}"
BIN_DEST="${PREFIX}/bin/remcode-agent"
SYSTEMD_DIR="${SYSTEMD_DIR:-/etc/systemd/system}"
SERVICE_USER="${SERVICE_USER:-root}"

mkdir -p "${PREFIX}/bin" "${SYSTEMD_DIR}"
install -m 0755 "${BUNDLE_DIR}/bin/remcode-agent" "${BIN_DEST}"

sed -e "s|__REM_BUNDLE_BINARY__|${BIN_DEST}|g" -e "s|__REM_BUNDLE_USER__|${SERVICE_USER}|g" \
  "${BUNDLE_DIR}/systemd/remcode-agent-client.service" > "${SYSTEMD_DIR}/remcode-agent-client.service"

sed -e "s|__REM_BUNDLE_BINARY__|${BIN_DEST}|g" -e "s|__REM_BUNDLE_USER__|${SERVICE_USER}|g" \
  "${BUNDLE_DIR}/systemd/remcode-agent-server.service" > "${SYSTEMD_DIR}/remcode-agent-server.service"

echo "Installed remcode-agent to ${BIN_DEST}"
echo "Systemd units written to ${SYSTEMD_DIR}"
echo "Enable with:"
echo "  systemctl enable --now remcode-agent-client.service"
echo "  systemctl enable --now remcode-agent-server.service"
