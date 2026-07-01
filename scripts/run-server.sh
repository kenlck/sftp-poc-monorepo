#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR/sftp-server-go"

go run ./cmd/sftp-dev-server -config ../poc/server/config.yaml
