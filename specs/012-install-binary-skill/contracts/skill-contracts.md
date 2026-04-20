# Skill Contracts: Binary Install Skill

**Branch**: `012-install-binary-skill` | **Date**: 2026-04-20

## install-binary Skill

**Invocation**: `/install-binary [args]`

**Purpose**: Build and install the `trino-super-cli` binary.

### Inputs

| Argument | Required | Description |
|----------|----------|-------------|
| (none) | — | Build binary locally to `./bin/trino-super-cli` |
| `--global` | No | Additionally install to `/usr/local/bin/` |
| `--platform linux` | No | Cross-compile for Linux amd64 |
| `--platform windows` | No | Cross-compile for Windows amd64 |
| `--platform all` | No | Build all platform variants |

### Outputs

**Success**:
- Binary exists at the target path(s)
- `./bin/trino-super-cli --version` returns version info
- Confirmation message with binary path and version

**Failure**:
- Clear error message indicating what went wrong
- Suggested remediation (install Go, check permissions, etc.)

### Exit Behavior

| Condition | Behavior |
|-----------|----------|
| Go not installed | Report error with Go installation instructions |
| Build failure | Report compilation error verbatim |
| Permission denied (global) | Suggest `sudo` or fallback to local install |
| Binary already exists | Rebuild (overwrite) without warning |

---

## trino-query Skill (Modified)

**Invocation**: `/trino-query [args]` (unchanged)

### New Pre-Execution Behavior

Before executing any query or action, the skill MUST:

1. Check if `./bin/trino-super-cli` exists
2. If not, check if `trino-super-cli` is available on PATH
3. If neither found, run `make build` to produce `./bin/trino-super-cli`
4. If build fails, report error and stop (do not attempt query)
5. Proceed with query using resolved binary path

### Binary Resolution Order (unchanged)

1. `./bin/trino-super-cli` (local build) — preferred
2. `trino-super-cli` (PATH-installed) — fallback

### Existing Contract (unchanged)

All existing query and action behaviors, flags, output formats, and error handling remain unchanged.
