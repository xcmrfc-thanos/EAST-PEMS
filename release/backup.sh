#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

TS="$(date +%Y%m%d_%H%M%S)"
BACKUP_DIR="backup_${TS}"
mkdir -p "${BACKUP_DIR}"
cp -a data "${BACKUP_DIR}/"
cp -a config "${BACKUP_DIR}/"
echo "Backup completed: ${BACKUP_DIR}"
