#!/usr/bin/env bash
# deploy.sh – install Docker + Docker Compose v2, build & start drawly
# Tested on: Amazon Linux 2023, Ubuntu 22.04 / 24.04
# Run as root or a user with sudo
set -euo pipefail

PROJECT_DIR="/opt/drawly"

############################################################
# 1. Install Docker
############################################################
if ! command -v docker &>/dev/null; then
  echo "==> Installing Docker …"
  if command -v dnf &>/dev/null; then
    dnf install -y docker
    systemctl enable --now docker
  else
    # Ubuntu / Debian
    curl -fsSL https://get.docker.com | sh
    systemctl enable --now docker
  fi
else
  echo "==> Docker already installed."
fi

############################################################
# 2. Install Docker Compose v2 (system-wide plugin)
############################################################
if ! docker compose version &>/dev/null 2>&1; then
  echo "==> Installing Docker Compose v2 plugin …"
  
  # Try package manager first
  if command -v dnf &>/dev/null && dnf list docker-compose-plugin &>/dev/null; then
    dnf install -y docker-compose-plugin
  elif command -v apt-get &>/dev/null; then
    apt-get update && apt-get install -y docker-compose-plugin
  else
    # Fallback: Manual download (most reliable across custom AMIs)
    echo "==> Downloading Docker Compose binary manually …"
    ARCH=$(uname -m)
    COMPOSE_VERSION="v2.27.0"
    # Common Docker plugin paths
    PLUGIN_DIR="/usr/local/lib/docker/cli-plugins"
    mkdir -p "$PLUGIN_DIR"
    curl -SL "https://github.com/docker/compose/releases/download/${COMPOSE_VERSION}/docker-compose-linux-${ARCH}" -o "$PLUGIN_DIR/docker-compose"
    chmod +x "$PLUGIN_DIR/docker-compose"
    # Also link to /usr/local/bin for convenience
    ln -sf "$PLUGIN_DIR/docker-compose" /usr/local/bin/docker-compose
  fi
else
  echo "==> Docker Compose v2 already installed."
fi

############################################################
# 3. Copy project files (if not running from inside the repo)
############################################################
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ "$SCRIPT_DIR" != "$PROJECT_DIR" ]; then
  echo "==> Copying project files to $PROJECT_DIR …"
  mkdir -p "$PROJECT_DIR"
  cp -r "$SCRIPT_DIR"/. "$PROJECT_DIR/"
fi

cd "$PROJECT_DIR"

############################################################
# 4. Build image and start container
############################################################
echo "==> Building Docker image …"
docker compose build

echo "==> Starting drawly …"
docker compose up -d

echo ""
echo "✅  drawly is running!"
PUBLIC_IP=$(curl -s --connect-timeout 3 ifconfig.me 2>/dev/null || echo "<your-ec2-public-ip>")
echo "   Open http://${PUBLIC_IP} in your browser."
echo ""
echo "   Useful commands:"
echo "     Logs:    docker compose -f $PROJECT_DIR/docker-compose.yml logs -f"
echo "     Restart: docker compose -f $PROJECT_DIR/docker-compose.yml up -d --build"
echo "     Stop:    docker compose -f $PROJECT_DIR/docker-compose.yml down"
