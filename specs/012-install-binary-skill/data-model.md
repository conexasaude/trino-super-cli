# Data Model: Binary Install Skill

**Branch**: `012-install-binary-skill` | **Date**: 2026-04-20

## Entities

### Binary Artifact

The compiled `trino-super-cli` executable produced by the build process.

| Attribute | Description |
|-----------|-------------|
| Path | File system location after build (`./bin/trino-super-cli` or `/usr/local/bin/trino-super-cli`) |
| Platform | Target OS/architecture (current system by default, or explicit cross-compile target) |
| Version | Git-derived version string injected via ldflags at build time |

**Validation Rules**:
- Binary MUST be executable (file exists + execute permission)
- Binary MUST respond to `--version` flag (validates successful build)

### Install Location

Where the binary is placed after the build/install process.

| Variant | Path | Notes |
|---------|------|-------|
| Local | `./bin/trino-super-cli` | Default. Relative to repository root. |
| Global | `/usr/local/bin/trino-super-cli` | Requires write permissions to `/usr/local/bin/`. |

**Resolution Order** (used by trino-query skill):
1. Check `./bin/trino-super-cli` (local)
2. Check `trino-super-cli` on PATH (global)
3. If neither found, trigger auto-install to local

## Relationships

```text
trino-query skill ──checks──> Binary Artifact
       │                          ▲
       │ (if missing)             │ (builds)
       └──triggers──> install-binary skill
```

## State Transitions

```text
[Not Built] ──make build──> [Local Binary at ./bin/]
[Local Binary] ──make install──> [Global Binary at /usr/local/bin/]
[Not Built] ──make install──> [Global Binary at /usr/local/bin/]
[Any state] ──make build──> [Local Binary at ./bin/] (overwrite)
```
