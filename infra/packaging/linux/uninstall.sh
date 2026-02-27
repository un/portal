#!/usr/bin/env bash
set -euo pipefail

PREFIX="${PREFIX:-/usr/local}"
BIN_DEST="${PREFIX}/bin/portal-agent"
SYSTEMD_DIR="${SYSTEMD_DIR:-/etc/systemd/system}"

rm -f "${BIN_DEST}"
rm -f "${SYSTEMD_DIR}/portal-agent-client.service"
rm -f "${SYSTEMD_DIR}/portal-agent-server.service"

echo "Removed portal-agent and systemd unit files"
echo "If services were enabled, disable manually with systemctl."
