#!/usr/bin/env bash
set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:-./backups}"
TIMESTAMP="$(date +%Y%m%d-%H%M%S)"
mkdir -p "${BACKUP_DIR}"

OUT_FILE="${BACKUP_DIR}/deploydock-db-${TIMESTAMP}.sql.gz"
if command -v docker >/dev/null 2>&1 && docker ps --format '{{.Names}}' | grep -q '^deploydock-postgres$'; then
  docker exec deploydock-postgres pg_dump -U "${POSTGRES_USER:-deploydock}" "${POSTGRES_DB:-deploydock}" | gzip > "${OUT_FILE}"
  echo "Backup written to ${OUT_FILE}"
else
  echo "PostgreSQL container not running; skipping pg_dump."
fi
