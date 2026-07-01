#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
KEY_TYPE="${1:-ed25519}"
KEY_PATH="$ROOT_DIR/poc/client/alice_${KEY_TYPE}"
KNOWN_HOSTS_PATH="$ROOT_DIR/poc/client/known_hosts"
LOCAL_FILE="$ROOT_DIR/poc/client/sample-upload.txt"
BATCH_FILE="$ROOT_DIR/poc/client/sftp-batch.txt"

if [[ "$KEY_TYPE" != "ed25519" && "$KEY_TYPE" != "rsa" ]]; then
  echo "Usage: ./scripts/poc-upload.sh [ed25519|rsa]" >&2
  exit 1
fi

test -f "$KEY_PATH"
test -f "$KNOWN_HOSTS_PATH"
test -f "$LOCAL_FILE"

cat > "$BATCH_FILE" <<EOF
mkdir demo
cd demo
put $LOCAL_FILE sample-upload.txt
ls -la
bye
EOF

sftp \
  -i "$KEY_PATH" \
  -P 2222 \
  -o UserKnownHostsFile="$KNOWN_HOSTS_PATH" \
  -o StrictHostKeyChecking=yes \
  -b "$BATCH_FILE" \
  alice@127.0.0.1
