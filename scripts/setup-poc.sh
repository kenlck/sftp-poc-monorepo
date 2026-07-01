#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CLIENT_DIR="$ROOT_DIR/poc/client"
SERVER_DATA_DIR="$ROOT_DIR/poc/server/data/alice"
ED25519_KEY_PATH="$CLIENT_DIR/alice_ed25519"
RSA_KEY_PATH="$CLIENT_DIR/alice_rsa"
KNOWN_HOSTS_PATH="$CLIENT_DIR/known_hosts"
ENV_POC_PATH="$ROOT_DIR/java-sftp-client-sample/.env.poc"
ENV_POC_ED25519_PATH="$ROOT_DIR/java-sftp-client-sample/.env.poc.ed25519"
ENV_POC_RSA_PATH="$ROOT_DIR/java-sftp-client-sample/.env.poc.rsa"

mkdir -p "$CLIENT_DIR" "$SERVER_DATA_DIR"

if [[ ! -f "$ED25519_KEY_PATH" ]]; then
  ssh-keygen -t ed25519 -f "$ED25519_KEY_PATH" -C "alice@sftp-poc" -N ""
fi

if [[ ! -f "$RSA_KEY_PATH" ]]; then
  ssh-keygen -t rsa -b 4096 -f "$RSA_KEY_PATH" -C "alice@sftp-poc" -N ""
fi

: > "$KNOWN_HOSTS_PATH"

echo "hello from local sftp poc" > "$CLIENT_DIR/sample-upload.txt"

cat > "$ENV_POC_ED25519_PATH" <<EOF
SFTP_HOST=127.0.0.1
SFTP_PORT=2222
SFTP_USERNAME=alice
SFTP_PRIVATE_KEY_PATH=$ED25519_KEY_PATH
SFTP_PRIVATE_KEY_PASSPHRASE=
SFTP_HOST_KEY_VERIFICATION=STRICT
SFTP_KNOWN_HOSTS_PATH=$KNOWN_HOSTS_PATH
SFTP_REMOTE_DIRECTORY=/demo
SFTP_CREATE_REMOTE_DIRECTORY_IF_MISSING=true
SFTP_TIMEOUT_MILLIS=10000
EOF

cat > "$ENV_POC_RSA_PATH" <<EOF
SFTP_HOST=127.0.0.1
SFTP_PORT=2222
SFTP_USERNAME=alice
SFTP_PRIVATE_KEY_PATH=$RSA_KEY_PATH
SFTP_PRIVATE_KEY_PASSPHRASE=
SFTP_HOST_KEY_VERIFICATION=STRICT
SFTP_KNOWN_HOSTS_PATH=$KNOWN_HOSTS_PATH
SFTP_REMOTE_DIRECTORY=/demo
SFTP_CREATE_REMOTE_DIRECTORY_IF_MISSING=true
SFTP_TIMEOUT_MILLIS=10000
EOF

cp "$ENV_POC_ED25519_PATH" "$ENV_POC_PATH"

echo "POC assets created."
echo "- client keys: $ED25519_KEY_PATH, $RSA_KEY_PATH"
echo "- known_hosts: $KNOWN_HOSTS_PATH"
echo "- server home: $SERVER_DATA_DIR"
echo "- java envs: $ENV_POC_ED25519_PATH, $ENV_POC_RSA_PATH"
echo "- default java env: $ENV_POC_PATH (ed25519)"
echo
echo "Next:"
echo "  1) ./scripts/run-server.sh"
echo "  2) ./scripts/refresh-known-hosts.sh"
echo "  3) ./scripts/poc-upload.sh  or  ./scripts/run-java-client.sh"
