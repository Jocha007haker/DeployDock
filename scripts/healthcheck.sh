#!/usr/bin/env bash
set -euo pipefail

API_URL="${1:-http://localhost:8080/api/health}"
echo "Checking DeployDock API at ${API_URL}..."
curl -fsS "${API_URL}"
echo ""
