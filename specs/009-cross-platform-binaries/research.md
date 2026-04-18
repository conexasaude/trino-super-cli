# Research: Cross-Platform Binaries

**Feature**: 009-cross-platform-binaries
**Date**: 2026-04-17

## Research Task 1: Go Cross-Compilation Approach

**Decision**: Use Go's built-in `GOOS`/`GOARCH` environment variables with the existing `go build` command. Add Makefile targets that set these variables per platform.

**Rationale**: Go has first-class cross-compilation support built into the toolchain. No external tools, plugins, or build systems are needed. The `go build` command with `GOOS=windows GOARCH=amd64` produces a Windows binary from any platform. This is the simplest approach and aligns with Constitution Principle I (Simplicity First).

**Alternatives considered**:
- goreleaser — rejected because it adds an external dependency for a task the standard toolchain handles.
- Docker-based builds — rejected because it adds complexity and requires Docker installed.
- GitHub Actions matrix — rejected for local builds; suitable for CI only and out of scope.

## Research Task 2: Binary Naming Convention

**Decision**: Use the pattern `trino-super-cli-{os}-{arch}` with `.exe` suffix for Windows. Examples: `trino-super-cli-linux-amd64`, `trino-super-cli-windows-amd64.exe`.

**Rationale**: This naming convention is standard in the Go ecosystem and clearly communicates the target platform. The `.exe` suffix is required for Windows executables and helps users identify the correct binary. This matches patterns used by popular Go projects (e.g., Hugo, Terraform).

**Alternatives considered**:
- Directory-per-platform (`bin/linux/amd64/trino-super-cli`) — rejected because it adds unnecessary directory nesting.
- No suffix (just `trino-super-cli`) — rejected because it would overwrite binaries and cause confusion.

## Research Task 3: Build Target Design

**Decision**: Add three new Makefile targets:
- `build-linux`: builds Linux amd64 binary
- `build-windows`: builds Windows amd64 binary
- `build-all`: builds both Linux and Windows (depends on the two above)

The existing `build` target remains unchanged.

**Rationale**: Providing individual targets per platform allows developers to build only what they need. `build-all` is the convenience target for CI or release builds. Keeping `build` unchanged ensures zero disruption to existing workflows.

**Alternatives considered**:
- Single `build-all` only — rejected because it removes the ability to build a single platform quickly.
- Parameterized target (`make build OS=linux`) — rejected because it's less discoverable and doesn't match Make conventions.

## Research Task 4: Version Metadata Embedding

**Decision**: Reuse the existing `LDFLAGS` variable from the Makefile for all cross-platform builds. The ldflags are OS-agnostic and work identically for cross-compilation.

**Rationale**: The current Makefile already constructs `LDFLAGS` with `-X` flags for version, git commit, and build date. These work with cross-compilation without any changes. Each platform binary gets the same version metadata.

**Alternatives considered**:
- Skip ldflags for cross-platform builds — rejected because version info is important for distribution.
- Different ldflags per platform — rejected because there's no reason for platform-specific metadata.
