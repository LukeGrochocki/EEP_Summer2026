#!/usr/bin/env sh
set -e

# deploy/bootstrap_vps.sh
# Usage: sudo ./deploy/bootstrap_vps.sh <git_repo_url> [target_dir] [domain]
# Example: sudo ./deploy/bootstrap_vps.sh git@github.com:you/eep.git /home/ubuntu/eep eep.example.com

GIT_REPO=$1
TARGET_DIR=${2:-/home/ubuntu/eep}
DOMAIN=$3

if [ -z "$GIT_REPO" ]; then
  echo "Usage: sudo $0 <git_repo_url> [target_dir] [domain]"
  exit 1
fi

echo "Bootstrapping VPS for EEP"

# Ensure running as root for installs and service management
if [ "$(id -u)" -ne 0 ]; then
  echo "This script expects to be run with sudo or as root." >&2
  exit 1
fi

OS_ID=$(grep -E '^ID=' /etc/os-release 2>/dev/null || true)
if echo "$OS_ID" | grep -qi "ubuntu\|debian"; then
  echo "Detected Debian/Ubuntu-like OS"
  apt update
  apt install -y ca-certificates curl gnupg lsb-release git
  # Docker
  if ! command -v docker >/dev/null 2>&1; then
    echo "Installing Docker"
    apt install -y docker.io
  fi
  # Compose plugin
  if ! docker compose version >/dev/null 2>&1; then
    echo "Installing Docker Compose plugin"
    apt install -y docker-compose-plugin
  fi
  # Optional: nginx and certbot will be installed later if domain is provided
else
  echo "Unsupported OS. This script is tested on Ubuntu/Debian." >&2
  exit 1
fi

echo "Creating target directory: ${TARGET_DIR}"
mkdir -p "$TARGET_DIR"
chown root:root "$TARGET_DIR"

if [ -d "$TARGET_DIR/.git" ]; then
  echo "Repository already exists at ${TARGET_DIR}, pulling latest"
  cd "$TARGET_DIR"
  git pull --rebase || true
else
  echo "Cloning ${GIT_REPO} into ${TARGET_DIR}"
  git clone "$GIT_REPO" "$TARGET_DIR"
fi

cd "$TARGET_DIR"

if [ -f .env ]; then
  echo ".env already exists; leaving it untouched"
else
  if [ -f .env.example ]; then
    echo "Creating .env from .env.example"
    cp .env.example .env
    # If domain provided, set APP_HOST
    if [ -n "$DOMAIN" ]; then
      sed -i "s|APP_HOST=.*|APP_HOST=https://${DOMAIN}|" .env || true
    fi
    echo "Please edit .env to set JWT_SECRET and any production secrets before proceeding."
  else
    echo "No .env.example present; create a .env file with required variables" >&2
  fi
fi

echo "Building and starting services with docker compose"
docker compose -f docker-compose.prod.yml pull || true
docker compose -f docker-compose.prod.yml build --pull
docker compose -f docker-compose.prod.yml up -d

echo "Waiting for healthcheck (max 60s)"
RETRIES=30
SLEEP=2
OK=0
for i in $(seq 1 $RETRIES); do
  sudo sed -i "s|if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if curl -sSf "http://localhost:8080/healthz" >/dev/null 2>if docker compose -f docker-compose.prod.yml exec -T server sh -c 'curl -sSf http://localhost:8080/healthz >/dev/null' >/dev/null 2>&1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then1; then|if curl -sSf \"http://localhost:${PORT:-8080}/healthz\" >/dev/null 2>&1; then|" deploy/bootstrap_vps.sh
  echo "Waiting for server... ($i/$RETRIES)"
  sleep $SLEEP
done

if [ "$OK" -ne 1 ]; then
  echo "Server did not become healthy within expected time. Check 'docker compose -f docker-compose.prod.yml logs -f server'"
  exit 1
fi

echo "Server is healthy and running."

if [ -n "$DOMAIN" ]; then
  echo "Setting up Nginx reverse proxy for ${DOMAIN}"
  apt install -y nginx
  CONF_PATH="/etc/nginx/sites-available/eep"
  cp deploy/nginx.conf "$CONF_PATH"
  sed -i "s/server_name eep.example.com;/server_name ${DOMAIN};/" "$CONF_PATH"
  ln -sf "$CONF_PATH" /etc/nginx/sites-enabled/eep
  nginx -t && systemctl restart nginx

  echo "Attempting to obtain TLS cert with certbot. Provide an email when prompted."
  apt install -y certbot python3-certbot-nginx
  certbot --nginx -d "$DOMAIN"
fi

echo "Bootstrap complete. Visit the site or run additional verification steps."
