# Implementation Plan: Trino Config File

**Branch**: `002-config-file` | **Date**: 2026-04-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `specs/002-config-file/spec.md`

## Summary

Add support for a key=value configuration file that provides default values
for all Trino connection settings. The tool reads from
`~/.config/trino-super-cli/config.properties` by default (or a custom path
via `--config`), and CLI flags override file values. This eliminates
repetitive flag passing for users who query the same cluster repeatedly.

## Technical Context

**Language/Version**: Go 1.22+ (existing project)
**Primary Dependencies**: Go standard library only (bufio, fmt, os, strconv, strings)
**Storage**: File-based config (~/.config/trino-super-cli/config.properties)
**Testing**: Go testing package + existing httptest pattern + integration tests
**Target Platform**: Linux, macOS (existing static binary)
**Project Type**: CLI (extending existing single-binary tool)
**Performance Goals**: Config file parsing < 10ms (trivial I/O)
**Constraints**: Zero external dependencies, backward-compatible with existing CLI
**Scale/Scope**: Single user, single config file per invocation

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | Key=value parser ~50 lines, stdlib only, no external deps |
| II. CLI Excellence | PASS | --config flag, sensible defaults, no config file = no error |
| III. Code Quality | PASS | New internal/configfile package, clean separation of concerns |
| IV. Test-Driven Development | PASS | Unit tests for parser, integration tests for merged config |
| V. User Experience | PASS | Zero-config by default, actionable error messages for bad files |
| VI. Agent-Friendly Design | PASS | Explicit --config flag, no interactive prompts |

**Constitution deviation**: Constitution Technology Standards specify
"XDG-compatible config directory (~/.config/trino-super-cli/) with YAML or
TOML format." This plan aligns the directory path (~/.config/trino-super-cli/)
but uses key=value format instead of YAML/TOML. Justification: the user
explicitly requested "property file" format, and Principle I (Simplicity
First) requires avoiding external dependencies — key=value is parseable with
stdlib while YAML/TOML require third-party libraries.

Post-Phase 1 re-check: All gates remain PASS. No violations.

## Project Structure

### Documentation (this feature)

```text
specs/002-config-file/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── config-contract.md  # Phase 1 output
└── checklists/
    └── requirements.md  # Spec quality checklist
```

### Source Code (repository root)

```text
trino-super-cli/
├── main.go                                # Updated: --config flag, merge logic
├── internal/
│   ├── config/
│   │   ├── config.go                      # Updated: --config flag, MergeFromFile
│   │   └── config_test.go                 # Updated: merge tests
│   ├── configfile/
│   │   ├── configfile.go                  # NEW: key=value parser, validation
│   │   └── configfile_test.go             # NEW: parser unit tests
│   ├── trino/
│   │   ├── client.go                      # Unchanged
│   │   ├── client_test.go                 # Unchanged
│   │   ├── types.go                       # Unchanged
│   │   └── types_test.go                  # Unchanged
│   └── version/
│       └── version.go                     # Unchanged
├── tests/
│   └── integration/
│       └── integration_test.go            # Updated: config file integration tests
├── Makefile                               # Unchanged
├── go.mod                                 # Unchanged
└── .gitignore                             # Unchanged
```

**Structure Decision**: Add a new `internal/configfile/` package to keep the
file parsing logic separate from the existing flag-based config. The config
package gains a `MergeFromFile` method that applies file values as defaults
for any flag not explicitly set. This follows the existing project conventions
and keeps each package focused on a single responsibility.

## Complexity Tracking

> No violations. All principles satisfied with the simplest approach.
