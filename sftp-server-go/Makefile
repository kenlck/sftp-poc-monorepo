.PHONY: run test build

run:
	go run ./cmd/sftp-dev-server -config config.example.yaml

test:
	go test ./...

build:
	go build -o bin/sftp-dev-server ./cmd/sftp-dev-server
