#!/usr/bin/env bash
set -euo pipefail

# LINKA One-Line Installer (Ubuntu / Debian)
# Usage: curl -fsSL https://raw.githubusercontent.com/aboolfazl-mhb/linka/main/scripts/install.sh | sudo bash

REPO="aboolfazl-mhb/linka"
INSTALL_BIN="/usr/local/bin/linka"
SRC_DIR="/opt/linka-src"
PORT="${LINKA_PORT:-8787}"

echo "=================================================="
echo "  LINKA OPSEC VPN + Multi-Hop Tor Suite Installer"
echo "=================================================="

if [ "$(id -u)" -ne 0 ]; then
  echo "Please run as root (use: sudo bash)"
  exit 1
fi

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64)  GOARCH="amd64" ;;
  aarch64) GOARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

echo "[1/5] Installing system dependencies..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq curl git ca-certificates tor openvpn wireguard-tools qrencode nftables golang-go

echo "[2/5] Installing sing-box engine (if missing)..."
if ! command -v sing-box >/dev/null 2>&1; then
  SB_VER="1.11.4"
  curl -fsSL "https://github.com/SagerNet/sing-box/releases/download/v${SB_VER}/sing-box-${SB_VER}-linux-${GOARCH}.tar.gz" -o /tmp/sing-box.tar.gz
  tar -xzf /tmp/sing-box.tar.gz -C /tmp
  install -m 755 "/tmp/sing-box-${SB_VER}-linux-${GOARCH}/sing-box" /usr/local/bin/sing-box
  mkdir -p /usr/local/lib/linka
  install -m 755 "/tmp/sing-box-${SB_VER}-linux-${GOARCH}/sing-box" /usr/local/lib/linka/sing-box
  rm -rf /tmp/sing-box.tar.gz "/tmp/sing-box-${SB_VER}-linux-${GOARCH}"
fi

echo "[3/5] Fetching & building LINKA from GitHub (${REPO})..."
if [ -d "${SRC_DIR}/.git" ]; then
  git -C "$SRC_DIR" pull --ff-only
else
  rm -rf "$SRC_DIR"
  git clone --depth 1 "https://github.com/${REPO}.git" "$SRC_DIR"
fi
cd "$SRC_DIR"
go build -o "${INSTALL_BIN}.new" ./cmd/linka
mv "${INSTALL_BIN}.new" "$INSTALL_BIN"
chmod 755 "$INSTALL_BIN"

echo "[4/5] Configuring systemd service (linka-web.service)..."
loginctl enable-linger root || true
cat >/etc/systemd/system/linka-web.service <<EOF
[Unit]
Description=LINKA OPSEC Web Control Panel
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
Environment=HOME=/root
Environment=XDG_RUNTIME_DIR=/run/user/0
Environment=DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/0/bus
ExecStart=${INSTALL_BIN} web serve --addr 0.0.0.0:${PORT} --tls
Restart=on-failure
RestartSec=3
UMask=0077

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now linka-web.service
sleep 2

echo "[5/5] Verifying installation..."
systemctl is-active --quiet linka-web.service && echo "Service: ACTIVE"
PUB_IP="$(curl -4 -fsS --max-time 4 https://api.ipify.org 2>/dev/null || hostname -I | awk '{print $1}')"
echo "=================================================="
echo "  LINKA Installed Successfully!"
echo "  Web Panel : https://${PUB_IP}:${PORT}"
echo "  Set Pass  : linka web set-password admin NEWPASS"
echo "=================================================="
