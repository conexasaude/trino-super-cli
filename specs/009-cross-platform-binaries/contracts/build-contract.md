# Build Contract: Cross-Platform Targets

**Feature**: 009-cross-platform-binaries
**Date**: 2026-04-17

## Interface

### Existing Target (unchanged)

```bash
make build
```

**Output**: `bin/trino-super-cli` (current platform binary)
**Exit code**: 0 on success

### New Targets

```bash
make build-linux
```
**Output**: `bin/trino-super-cli-linux-amd64`
**Exit code**: 0 on success

```bash
make build-windows
```
**Output**: `bin/trino-super-cli-windows-amd64.exe`
**Exit code**: 0 on success

```bash
make build-all
```
**Output**: Both `bin/trino-super-cli-linux-amd64` AND `bin/trino-super-cli-windows-amd64.exe`
**Exit code**: 0 on success, non-zero if any platform build fails

## Output Contract

### Success
- All specified binaries exist in `bin/`
- Each binary has version metadata embedded
- Running `./bin/trino-super-cli-linux-amd64 --version` prints version, commit, and build date
- Running `./bin/trino-super-cli-windows-amd64.exe --version` prints version, commit, and build date

### Failure
- Build fails with Go compiler errors written to stderr
- Partial builds: if one platform fails, `build-all` reports the failure; successful binaries remain in `bin/`

## Constraints

- `build` target MUST NOT change behavior
- `build-all` MUST produce both binaries in a single invocation
- All targets MUST work from any development OS (cross-compilation)
- `bin/` directory MUST be auto-created if missing
