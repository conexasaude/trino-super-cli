# Data Model: Cross-Platform Binaries

**Feature**: 009-cross-platform-binaries
**Date**: 2026-04-17

## Entities

### Build Target

A Makefile target that produces one or more binaries.

| Field | Type | Description |
|-------|------|-------------|
| Name | string | Makefile target name (e.g., `build`, `build-all`, `build-linux`, `build-windows`) |
| Output | string[] | Binaries produced by this target |
| GOOS | string | Target operating system (`linux`, `windows`) |
| GOARCH | string | Target architecture (`amd64`) |

**Current targets** (unchanged):

| Target | GOOS | GOARCH | Output |
|--------|------|--------|--------|
| `build` | (current) | (current) | `bin/trino-super-cli` |

**New targets**:

| Target | GOOS | GOARCH | Output |
|--------|------|--------|--------|
| `build-linux` | linux | amd64 | `bin/trino-super-cli-linux-amd64` |
| `build-windows` | windows | amd64 | `bin/trino-super-cli-windows-amd64.exe` |
| `build-all` | — | — | Both of the above |

### Platform Binary

A compiled executable targeting a specific OS and architecture.

| Field | Type | Description |
|-------|------|-------------|
| Filename | string | Name including platform suffix (e.g., `trino-super-cli-linux-amd64`) |
| Target OS | string | Operating system the binary runs on |
| Target Arch | string | CPU architecture |
| Version | string | Embedded version string |
| Git Commit | string | Embedded short commit hash |
| Build Date | string | Embedded UTC timestamp |

### Build Artifacts in `bin/`

```text
bin/
├── trino-super-cli                    # Default build (current platform)
├── trino-super-cli-linux-amd64        # Cross-compiled for Linux
└── trino-super-cli-windows-amd64.exe  # Cross-compiled for Windows
```
