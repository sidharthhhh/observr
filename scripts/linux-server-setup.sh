#!/usr/bin/env bash
# Production Linux Server Bootstrap Script for Observr.
# Tested for Ubuntu/Debian (apt) and RHEL/Rocky/Amazon Linux (dnf/yum).
# Installs Docker Engine, Compose plugin, core tools, OS tuning, UFW firewall,
# and optional systemd service for automatic startup on reboot.
#
# Usage:
#   sudo ./scripts/linux-server-setup.sh
#   ALLOW_DIRECT_PORTS=1 sudo ./scripts/linux-server-setup.sh   # Also open 3000/8080 if no reverse proxy yet

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
TARGET_USER="${SUDO_USER:-$USER}"
ALLOW_DIRECT_PORTS="${ALLOW_DIRECT_PORTS:-0}"
INSTALL_SYSTEMD="${INSTALL_SYSTEMD:-1}"

if [ "$(uname -s)" != "Linux" ]; then
    echo "Error: linux-server-setup.sh is intended for Linux hosts." >&2
    exit 1
fi

if [ "$EUID" -ne 0 ]; then
    echo "Please run as root or with sudo: sudo $0" >&2
    exit 1
fi

echo "=== Observr Linux Server Provisioning ==="
echo "Target user: $TARGET_USER"
echo "Project root: $PROJECT_ROOT"

# 1. Install OS packages & Docker Engine
if command -v apt-get >/dev/null 2>&1; then
    export DEBIAN_FRONTEND=noninteractive
    apt-get update -y
    apt-get install -y ca-certificates curl gnupg lsb-release git make openssl python3 ufw

    if ! command -v docker >/dev/null 2>&1; then
        echo "[Setup] Installing Docker Engine via official apt repository..."
        install -m 0755 -d /etc/apt/keyrings
        . /etc/os-release
        curl -fsSL "https://download.docker.com/linux/${ID}/gpg" | gpg --dearmor -o /etc/apt/keyrings/docker.gpg
        chmod a+r /etc/apt/keyrings/docker.gpg
        echo \
          "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/${ID} \
          ${VERSION_CODENAME} stable" > /etc/apt/sources.list.d/docker.list
        apt-get update -y
        apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
    fi
elif command -v dnf >/dev/null 2>&1 || command -v yum >/dev/null 2>&1; then
    PKG_MGR="dnf"
    command -v dnf >/dev/null 2>&1 || PKG_MGR="yum"
    $PKG_MGR install -y ca-certificates curl git make openssl python3
    if ! command -v docker >/dev/null 2>&1; then
        echo "[Setup] Installing Docker Engine..."
        curl -fsSL https://get.docker.com | sh
    fi
else
    echo "Unsupported package manager. Install Docker, Docker Compose v2, make, curl, openssl, python3 manually." >&2
    exit 1
fi

# 2. Enable Docker and grant target user docker access
systemctl enable docker
systemctl start docker
if id "$TARGET_USER" >/dev/null 2>&1; then
    usermod -aG docker "$TARGET_USER" || true
fi

# 3. Kernel sysctl tuning for Redis, ClickHouse, and high-throughput HTTP ingestion
cat <<'EOF' > /etc/sysctl.d/99-observr.conf
vm.overcommit_memory = 1
net.core.somaxconn = 4096
fs.file-max = 2097152
EOF
sysctl --system >/dev/null

# 4. Firewall setup (UFW on Debian/Ubuntu)
if command -v ufw >/dev/null 2>&1; then
    echo "[Firewall] Configuring UFW rules..."
    ufw default deny incoming
    ufw default allow outgoing
    ufw allow 22/tcp comment 'SSH'
    ufw allow 80/tcp comment 'HTTP (TLS redirect/ACME)'
    ufw allow 443/tcp comment 'HTTPS reverse proxy'
    if [ "$ALLOW_DIRECT_PORTS" = "1" ]; then
        ufw allow 3000/tcp comment 'Observr Dashboard (direct)'
        ufw allow 8080/tcp comment 'Observr Ingestion API (direct)'
    fi
    # Keep 5432 (Postgres), 6379 (Redis), 8123/9000 (ClickHouse), 8081/8082 internal-only
    ufw --force enable
fi

# 5. Create local data/backup directories
mkdir -p "$PROJECT_ROOT/backups"
chown -R "$TARGET_USER":"$TARGET_USER" "$PROJECT_ROOT/backups" 2>/dev/null || true

# 6. Install systemd service for auto-start on boot
if [ "$INSTALL_SYSTEMD" = "1" ] && [ -d /etc/systemd/system ]; then
    cat <<EOF > /etc/systemd/system/observr.service
[Unit]
Description=Observr API Observability Platform
Requires=docker.service
After=docker.service network-online.target
Wants=network-online.target

[Service]
Type=oneshot
RemainAfterExit=yes
WorkingDirectory=${PROJECT_ROOT}
ExecStart=/usr/bin/docker compose up -d
ExecStop=/usr/bin/docker compose down
TimeoutStartSec=0

[Install]
WantedBy=multi-user.target
EOF
    systemctl daemon-reload
    systemctl enable observr.service
    echo "[Systemd] Installed and enabled observr.service"
fi

echo ""
echo "=== Server Bootstrap Complete ==="
echo "Next steps:"
echo "  1. Log out and back in (or run: newgrp docker) so '$TARGET_USER' picks up docker group permissions."
echo "  2. Run: make env && nano .env   (configure FRONTEND_URL and SMTP_* if needed)"
echo "  3. Run: make run                 (checks environment, builds, starts stack, runs DB setup & smoke tests)"
