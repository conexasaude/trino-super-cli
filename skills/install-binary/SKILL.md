---
name: install-binary
description: Build and install the trino-super-cli binary. Supports local build (./bin/), global install (/usr/local/bin/), and cross-platform compilation (Linux amd64, Windows amd64).
metadata:
  author: trino-super-cli
  source: skills/install-binary/SKILL.md
  user-invocable: true
---

# Install Binary Skill

Build and install the `trino-super-cli` binary from source.

## Usage

```
/install-binary                # Build locally to ./bin/trino-super-cli
/install-binary --global       # Build and install globally to /usr/local/bin/
/install-binary --platform linux    # Cross-compile for Linux amd64
/install-binary --platform windows  # Cross-compile for Windows amd64
/install-binary --platform all      # Build all platform variants
```

---

## Step 1: Check Prerequisites

Verify Go is installed and meets the minimum version:

```bash
go version
```

- If this fails, report to the user:
  > Go is required to build trino-super-cli. Install Go 1.25.0+ from https://go.dev/dl/

- If Go is present but the version is older than 1.25.0, warn the user:
  > Go 1.25.0+ is required. Current version: `<detected version>`. Please upgrade.

---

## Step 2: Build the Binary

Choose the build command based on the user's request:

### Default: Local build (current platform)

```bash
make build
```

This produces `./bin/trino-super-cli`.

### Global install

```bash
make install
```

This builds the binary and copies it to `/usr/local/bin/trino-super-cli`.

If the copy fails with a permission error:
1. Try `sudo make install`
2. If the user prefers not to use sudo, fall back to local build: `make build`

---

## Step 3: Verify the Build

After building, verify the binary is working:

```bash
./bin/trino-super-cli --version
```

Or for global install:

```bash
trino-super-cli --version
```

Report the version to the user as confirmation.

---

## Cross-Platform Builds

Build binaries for platforms other than the current system.

### Linux amd64

```bash
make build-linux
```

Output: `./bin/trino-super-cli-linux-amd64`

### Windows amd64

```bash
make build-windows
```

Output: `./bin/trino-super-cli-windows-amd64.exe`

### All platforms

```bash
make build-all
```

Output:
- `./bin/trino-super-cli-linux-amd64`
- `./bin/trino-super-cli-windows-amd64.exe`

### Verification

After cross-compiling, verify the binary is a valid executable for the target platform:

```bash
file ./bin/trino-super-cli-linux-amd64
file ./bin/trino-super-cli-windows-amd64.exe
```

---

## Error Handling

| Error | Cause | Resolution |
|-------|-------|------------|
| `go: command not found` | Go not installed | Install Go 1.25.0+ from https://go.dev/dl/ |
| Build compilation error | Source code issue | Report the full `go build` error output to the user |
| `Permission denied` on `/usr/local/bin/` | Insufficient write permissions | Use `sudo make install` or fall back to `make build` |
| `make: command not found` | Make not installed | Install `make` via system package manager |
| `bin/` directory missing | Clean state | `make build` creates it automatically |

---

## Output Files

| Build Command | Output Path |
|---------------|-------------|
| `make build` | `./bin/trino-super-cli` |
| `make install` | `/usr/local/bin/trino-super-cli` |
| `make build-linux` | `./bin/trino-super-cli-linux-amd64` |
| `make build-windows` | `./bin/trino-super-cli-windows-amd64.exe` |
| `make build-all` | All of the above (except `make install` path) |
