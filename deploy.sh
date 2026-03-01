#!/usr/bin/env bash
# deploy.sh – run once on a fresh Amazon Linux 2023 / Ubuntu EC2 instance
# to install Docker, copy the project, build, and start drawly.
#
# Usage on the EC2 instance:
#   curl -fsSL https://raw.githubusercontent.com/YOUR_USER/drawly/main/deploy.sh | bash
# OR copy this file and run:
#   bash deploy.sh
set -euo pipefail

PROJECT_DIR="/opt/drawly"

############################################################
# 1. Install Docker + Docker Compose plugin
############################################################
if ! command -v docker &>/dev/null; then
  echo "==> Installing Docker …"
  # Works on Amazon Linux 2023 and Ubuntu 22/24
  if command -v dnf &>/dev/null; then
    sudo dnf install -y docker
    sudo systemctl enable --now docker
    sudo usermod -aG docker "$USER"
  else
    # Ubuntu / Debian path
    curl -fsSL https://get.docker.com | sudo sh
    sudo systemctl enable --now docker
    sudo usermod -aG docker "$USER"
  fi
  # Docker Compose plugin (v2)
  DOCKER_CONFIG="${DOCKER_CONFIG:-$HOME/.docker}"
  mkdir -p "$DOCKER_CONFIG/cli-plugins"
  curl -SL \
    "https://github.com/docker/compose/releases/download/v2.27.0/docker-compose-linux-$(uname -m)" \
    -o "$DOCKER_CONFIG/cli-plugins/docker-compose"
  chmod +x "$DOCKER_CONFIG/cli-plugins/docker-compose"
else
  echo "==> Docker already installed, skipping."
fi

############################################################
# 2. Copy project files  (if not already there)
############################################################
if [ ! -d "$PROJECT_DIR" ]; then
  echo "==> Creating $PROJECT_DIR …"
  sudo mkdir -p "$PROJECT_DIR"
  sudo chown "$USER":"$USER" "$PROJECT_DIR"
  # If you're running this from inside the repo:
  cp -r . "$PROJECT_DIR"
fi

cd "$PROJECT_DIR"

############################################################
# 3. Build image and start container
############################################################
echo "==> Building Docker image …"
docker compose build

echo "==> Starting drawly …"
docker compose up -d

echo ""
echo "✅  drawly is running!"
echo "   Open http://$(curl -s ifconfig.me) in your browser."
echo "   Logs: docker compose -f $PROJECT_DIR/docker-compose.yml logs -f"
