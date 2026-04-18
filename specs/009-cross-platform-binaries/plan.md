# Implementation Plan: Cross-Platform Binaries

**Branch**: `009-cross-platform-binaries` | **Date**: 2026-04-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/009-cross-platform-binaries/spec.md`

## Summary

Add cross-compilation targets to the existing Makefile so that `make build-all` produces binaries for Linux (amd64) and Windows (amd64) in the `bin/` directory. Each binary is named with its target platform (e.g., `trino-super-cli-linux-amd64`, `trino-super-cli-windows-amd64.exe`). The existing `make build` target remains unchanged.

## Technical Context

**Language/Version**: Go 1.25.0 (existing project)
**Primary Dependencies**: Go toolchain cross-compilation (GOOS/GOARCH)
**Storage**: N/A
**Testing**: `go test ./...` + manual binary execution on target platforms
**Target Platform**: Linux amd64, Windows amd64
**Project Type**: CLI tool (existing)
**Performance Goals**: N/A (build-time concern only)
**Constraints**: Must not change existing `make build` behavior; cross-compilation must work from any OS
**Scale/Scope**: 2 platform targets (Linux amd64, Windows amd64)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | Adding Makefile targets only; no new dependencies or tools |
| II. CLI Excellence | PASS | Binaries are standard executables with proper naming |
| III. Code Quality | PASS | No Go code changes; build configuration only |
| IV. Test-Driven Development | PASS | Existing tests validate binary correctness on each platform |
| V. User Experience | PASS | Default build unchanged; new target is additive |
| VI. Agent-Friendly Design | PASS | Build targets are scriptable and well-named |

**Result**: All gates PASS. No violations to justify.

## Project Structure

### Documentation (this feature)

```text
specs/009-cross-platform-binaries/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── build-contract.md
└── tasks.md
```

### Source Code (repository root)

```text
Makefile                    # Modified: add build-all and build-linux, build-windows targets
bin/
├── trino-super-cli                  # Current platform (existing, unchanged)
├── trino-super-cli-linux-amd64      # Linux binary (new)
└── trino-super-cli-windows-amd64.exe # Windows binary (new)
```

**Structure Decision**: Single file change (Makefile). The `bin/` directory gains platform-specific binaries. No new source files needed.

## Complexity Tracking

> No violations — section intentionally empty.
