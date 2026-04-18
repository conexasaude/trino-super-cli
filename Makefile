.PHONY: build test lint install clean ci build-linux build-windows build-all

# Build variables
BINARY_NAME=trino-super-cli
BINARY_NAME_LINUX=trino-super-cli-linux-amd64
BINARY_NAME_WINDOWS=trino-super-cli-windows-amd64.exe
BUILD_DIR=bin
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
GIT_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# Ldflags for version injection
LDFLAGS=-ldflags "-X github.com/lucaspassos/trino-super-cli/internal/version.Version=$(VERSION) \
	-X github.com/lucaspassos/trino-super-cli/internal/version.GitCommit=$(GIT_COMMIT) \
	-X github.com/lucaspassos/trino-super-cli/internal/version.BuildDate=$(BUILD_DATE)"

build:
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .

build-linux:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_LINUX) .

build-windows:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_WINDOWS) .

build-all: build-linux build-windows

test:
	go test ./... -v

lint:
	go vet ./...

install: build
	cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

clean:
	rm -rf $(BUILD_DIR)

ci: lint test build-all
