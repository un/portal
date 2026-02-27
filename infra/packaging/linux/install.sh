#!/usr/bin/env bash
set -euo pipefail

BUNDLE_DIR="$(cd "$(dirname "$0")" && pwd)"
PREFIX="${PREFIX:-/usr/local}"
BIN_DEST="${PREFIX}/bin/portal-agent"
SYSTEMD_DIR="${SYSTEMD_DIR:-/etc/systemd/system}"
SERVICE_USER="${SERVICE_USER:-root}"

mkdir -p "${PREFIX}/bin" "${SYSTEMD_DIR}"
install -m 0755 "${BUNDLE_DIR}/bin/portal-agent" "${BIN_DEST}"

sed -e "s|__REM_BUNDLE_BINARY__|${BIN_DEST}|g" -e "s|__REM_BUNDLE_USER__|${SERVICE_USER}|g" \
  "${BUNDLE_DIR}/systemd/portal-agent-client.service" > "${SYSTEMD_DIR}/portal-agent-client.service"

sed -e "s|__REM_BUNDLE_BINARY__|${BIN_DEST}|g" -e "s|__REM_BUNDLE_USER__|${SERVICE_USER}|g" \
  "${BUNDLE_DIR}/systemd/portal-agent-server.service" > "${SYSTEMD_DIR}/portal-agent-server.service"

echo "Installed portal-agent to ${BIN_DEST}"
echo "Systemd units written to ${SYSTEMD_DIR}"
echo "Enable with:"
echo "  systemctl enable --now portal-agent-client.service"
echo "  systemctl enable --now portal-agent-server.service"
