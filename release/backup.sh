#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

TS="$(date +%Y%m%d_%H%M%S)"
BACKUP_DIR="backup_${TS}"
mkdir -p "${BACKUP_DIR}"

cp -a data "${BACKUP_DIR}/"
rm -rf "${BACKUP_DIR}/data/files/.chunks"

cp -a config "${BACKUP_DIR}/"
echo "Backup completed: ${BACKUP_DIR}"
echo "Note: incomplete upload chunks in data/files/.chunks are excluded."
