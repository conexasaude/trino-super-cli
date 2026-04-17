.PHONY: build test lint install clean ci

# Build variables
BINARY_NAME=trino-super-cli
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

test:
	go test ./... -v

lint:
	go vet ./...

install: build
	cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

clean:
	rm -rf $(BUILD_DIR)

ci: lint test build
