#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
KNOWN_HOSTS_PATH="$ROOT_DIR/poc/client/known_hosts"
mkdir -p "$(dirname "$KNOWN_HOSTS_PATH")"
ssh-keyscan -p 2222 127.0.0.1 > "$KNOWN_HOSTS_PATH"
echo "Updated $KNOWN_HOSTS_PATH"
