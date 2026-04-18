# Implementation Plan: Environment Variable Connection Configuration

**Branch**: `010-env-var-connection` | **Date**: 2026-04-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/010-env-var-connection/spec.md`

## Summary

Add environment variable support for all Trino connection parameters (TRINO_HOST, TRINO_USER, TRINO_PASSWORD, etc.) and `${VAR}` expansion in config.properties files. Precedence: CLI flags > environment variables > config file > defaults. Implementation uses Go standard library only (os.Getenv, os.ExpandEnv).

## Technical Context

**Language/Version**: Go 1.25.0
**Primary Dependencies**: Go standard library only (os, strconv, strings)
**Storage**: File-based config (~/.config/trino-super-cli/config.properties)
**Testing**: Go testing package, table-driven tests
**Target Platform**: Linux, macOS, Windows
**Project Type**: CLI tool
**Performance Goals**: N/A (environment variable lookup is O(1))
**Constraints**: No external dependencies, Go standard library only
**Scale/Scope**: Single user CLI tool, 9 environment variable mappings

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | Uses os.Getenv and os.ExpandEnv from standard library. No new dependencies. Adds one method (MergeFromEnv) and modifies one existing function (ParseFile for expansion). |
| II. CLI Excellence | PASS | Environment variables are standard Unix CLI convention. Follows patterns from psql (PGHOST), mysql (MYSQL_HOST), etc. |
| III. Code Quality | PASS | New methods follow existing patterns (MergeFromFile, ParseFile). Same validation rules applied to env var values. |
| IV. Test-Driven Development | PASS | Unit tests for MergeFromEnv, config file expansion, and integration tests for precedence. |
| V. User Experience | PASS | Error messages updated to mention environment variables. Zero-config possible when env vars set. |
| VI. Agent-Friendly Design | PASS | Environment variables are ideal for agent/Automation consumption. No interactive prompts added. |

**Post-Phase 1 re-check**: All gates remain PASS. No new dependencies, no complexity introduced.

## Project Structure

### Documentation (this feature)

```text
specs/010-env-var-connection/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
└── contracts/           # Phase 1 output
```

### Source Code (repository root)

```text
internal/
├── config/
│   ├── config.go              # MODIFY: add MergeFromEnv(), update Validate() error messages
│   ├── config_test.go         # MODIFY: add env var validation tests
│   └── config_merge_test.go   # MODIFY: add MergeFromEnv tests, precedence tests
├── configfile/
│   ├── configfile.go          # MODIFY: add ${VAR} expansion in ParseFile()
│   └── configfile_test.go     # MODIFY: add expansion tests
├── action/                    # NO CHANGES
├── formatter/                 # NO CHANGES
├── trino/                     # NO CHANGES
└── version/                   # NO CHANGES
main.go                        # MODIFY: call MergeFromEnv between ParseFlags and MergeFromFile
main_test.go                   # MODIFY: add integration-level tests
Makefile                       # NO CHANGES
```

**Structure Decision**: Uses existing single-project layout. All changes are in `internal/config/` and `internal/configfile/` packages plus `main.go`.

## Implementation Approach

### 1. Environment Variable Reading (internal/config/config.go)

Add `MergeFromEnv(fset *flagsSet)` method on Config struct. This method:
- Defines the TRINO_* → field mapping
- For each field not already set by CLI flags, reads the corresponding TRINO_* env var
- Applies same validation as config file values (port numeric, ssl/insecure boolean)
- Treats empty-string env vars as unset

### 2. Config File Variable Expansion (internal/configfile/configfile.go)

Modify `ParseFile()` to expand `${VAR}` references in values after parsing:
- Use Go's `os.ExpandEnv()` on each value after trimming
- Expansion happens before validation and merging
- Undefined variables resolve to empty string (standard os.ExpandEnv behavior)

### 3. Integration in main.go

Insert `MergeFromEnv` call in the correct precedence order:
```
ParseFlags → MergeFromEnv → MergeFromFile → Validate
```

### 4. Error Messages (internal/config/config.go)

Update `Validate()` to mention environment variables alongside CLI flags in missing-required error messages:
```
missing required configuration: --host (or TRINO_HOST), --user (or TRINO_USER), --password (or TRINO_PASSWORD)
```

### 5. Help Text (main.go)

Update `printHelp()` to document environment variable support and `${VAR}` config file syntax.

## Complexity Tracking

> No constitution violations. No entries needed.
