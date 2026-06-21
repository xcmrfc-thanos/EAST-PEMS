#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

echo "Starting EAST-PEMS server..."
sleep 2
(xdg-open "http://localhost:8000" >/dev/null 2>&1 || true) &
chmod +x ./east-pems
./east-pems server -c config/settings.sqlite.yml
