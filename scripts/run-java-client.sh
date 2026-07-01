#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
KEY_TYPE="${1:-ed25519}"

case "$KEY_TYPE" in
  ed25519) ENV_FILE="$ROOT_DIR/java-sftp-client-sample/.env.poc.ed25519" ;;
  rsa) ENV_FILE="$ROOT_DIR/java-sftp-client-sample/.env.poc.rsa" ;;
  *)
    echo "Usage: ./scripts/run-java-client.sh [ed25519|rsa]" >&2
    exit 1
    ;;
esac

if ! command -v mvn >/dev/null 2>&1; then
  echo "mvn not found. Install Maven first, then rerun this script." >&2
  exit 1
fi

if [[ ! -f "$ENV_FILE" ]]; then
  echo "Missing $ENV_FILE. Run ./scripts/setup-poc.sh first." >&2
  exit 1
fi

cd "$ROOT_DIR/java-sftp-client-sample"
set -a
source "$ENV_FILE"
set +a
mvn spring-boot:run
