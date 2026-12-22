#!/usr/bin/env bash
set -euo pipefail

echo "=== DeployDock Installer ==="

if ! command -v docker >/dev/null 2>&1; then
  echo "Error: Docker is required. Install Docker Engine first." >&2
  exit 1
fi

if [ ! -f ".env" ]; then
  cp .env.example .env
  echo "Created .env from .env.example"
fi

docker compose up -d --build
echo "DeployDock is running. Frontend: http://localhost | API: http://localhost:8080/api/health"
