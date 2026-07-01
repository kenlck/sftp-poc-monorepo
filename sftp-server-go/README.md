# SFTP Dev Server

A configurable Go SFTP server for local development and integration testing of SFTP clients (including Java libraries).

## Prerequisites

- Go 1.26+
- Optional: Docker for containerized runs

## Quick start (local binary)

1. Copy the example config and set a password:

```bash
cp config.example.yaml config.yaml
export ALICE_PASSWORD=secret
mkdir -p data keys
```

2. Start the server:

```bash
make run
# or
go run ./cmd/sftp-dev-server -config config.yaml
```

The server listens on `:2222` by default.

## Configuration

- Config path resolution: `-config` flag → `SFTP_CONFIG` env → `./config.yaml`
- Listen address override: set `SFTP_LISTEN` (e.g. `:2223`)
- Password env substitution: use `${VAR_NAME}` in YAML values
- Host key: auto-generated Ed25519 key at first start, reused afterward (RSA supported via `host_key.algorithm: rsa`)

See [config.example.yaml](config.example.yaml) for the full YAML shape.

## Authentication

Each user supports password auth, public-key auth, or both (either method is sufficient per connection).

### Password

```bash
sftp -P 2222 alice@127.0.0.1
```

### Public key

Add your public key to `authorized_keys` in the config (file path or inline string), then connect with your private key:

```bash
sftp -P 2222 -i ~/.ssh/id_ed25519 alice@127.0.0.1
```

## Host key trust

On first connect, your SFTP client will prompt to trust the server host key. The key is written to the path configured in `host_key.path` (default `./data/host_key`).

For Java clients, pin the host key fingerprint from:

```bash
ssh-keygen -lf data/host_key
```

Or disable strict host key checking only in local dev tests.

## Docker

Build and run with mounted config, host key, and user data directories:

```bash
docker build -t sftp-dev-server .
mkdir -p data keys
cp config.example.yaml config.yaml
export ALICE_PASSWORD=secret

docker run --rm -p 2222:2222 \
  -e ALICE_PASSWORD \
  -e SFTP_LISTEN=:2222 \
  -v "$PWD/config.yaml:/config/config.yaml:ro" \
  -v "$PWD/data:/app/data" \
  -v "$PWD/keys:/app/keys:ro" \
  sftp-dev-server
```

## Java client testing

Example connection parameters:

- Host: `127.0.0.1`
- Port: `2222`
- Username: `alice`
- Password: value of `ALICE_PASSWORD`, or use a configured private key
- Remote path: `/` (chrooted to the user's `root_dir`)

## Development

```bash
make test
go test ./...
```

Enable debug logging for SFTP operations:

```bash
go run ./cmd/sftp-dev-server -config config.yaml -debug
# or
LOG_LEVEL=debug go run ./cmd/sftp-dev-server -config config.yaml
```

## Project layout

- `cmd/sftp-dev-server` — entrypoint
- `internal/config` — YAML loading and validation
- `internal/auth` — password and public-key authentication
- `internal/hostkey` — host key load/generate
- `internal/server` — SSH/SFTP server
- `test/integration` — end-to-end SFTP tests
