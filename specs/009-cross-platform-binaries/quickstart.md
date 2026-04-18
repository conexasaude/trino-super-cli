# Quickstart: Cross-Platform Binaries

**Feature**: 009-cross-platform-binaries
**Date**: 2026-04-17

## Build for Current Platform (unchanged)

```bash
make build
```

Produces `bin/trino-super-cli` for the current OS.

## Build for All Platforms

```bash
make build-all
```

Produces:
- `bin/trino-super-cli-linux-amd64`
- `bin/trino-super-cli-windows-amd64.exe`

## Build for a Single Platform

```bash
# Linux only
make build-linux

# Windows only
make build-windows
```

## Verify a Binary

```bash
# Check version info
./bin/trino-super-cli-linux-amd64 --version
./bin/trino-super-cli-windows-amd64.exe --version
```

## Test on Target Platform

Copy the appropriate binary to the target machine and run:

```bash
# On Linux
./trino-super-cli-linux-amd64 --host trino.example.com --user admin --password secret --query "SELECT 1"

# On Windows (PowerShell)
.\trino-super-cli-windows-amd64.exe --host trino.example.com --user admin --password secret --query "SELECT 1"
```

## CI Integration

```bash
# Build all platforms for release
make build-all

# Verify tests pass
make test

# Upload bin/ contents to GitHub Releases
```
