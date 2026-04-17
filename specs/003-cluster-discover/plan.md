# Implementation Plan: Trino Cluster Discovery

**Branch**: `003-cluster-discover` | **Date**: 2026-04-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `specs/003-cluster-discover/spec.md`

## Summary

Add discovery actions to the CLI that allow users to explore a Trino cluster's
metadata — catalogs, schemas, tables, views, and columns — without writing SQL.
A new `--action` flag accepts `list-catalogs`, `list-schemas`, `list-tables`,
`describe`, and `scrape`. Actions generate the appropriate SQL internally,
execute it via the existing Trino client, and format output as either
human-readable tables (default for actions) or JSON (default for --query).
The scrape action traverses the entire cluster hierarchy in one command.

## Technical Context

**Language/Version**: Go 1.22+ (existing project)
**Primary Dependencies**: Go standard library only (fmt, strings, text/tabwriter, encoding/json, io, os)
**Storage**: N/A (reads from Trino cluster via REST API)
**Testing**: Go testing package + httptest + integration tests (existing pattern)
**Target Platform**: Linux, macOS (existing static binary)
**Project Type**: CLI (extending existing single-binary tool)
**Performance Goals**: Scrape 50+ tables with columns in under 60 seconds
**Constraints**: Zero external dependencies, backward-compatible with existing --query mode
**Scale/Scope**: Single cluster per invocation, hundreds of catalogs/schemas/tables

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | Actions are thin wrappers — generate SQL, run via existing client, format output |
| II. CLI Excellence | PASS | Both table and JSON formats, --help examples for actions, semantic exit codes |
| III. Code Quality | PASS | New internal/action and internal/formatter packages, clean separation |
| IV. Test-Driven Development | PASS | Unit tests per package, integration tests for each action |
| V. User Experience | PASS | Clear errors for missing params, scrape continues on permission errors |
| VI. Agent-Friendly Design | PASS | JSON output available for all actions, structured and self-describing |

**Constitution deviation**: None. Feature 002 already justified key=value config
over YAML/TOML. This feature adds no new deviations.

Post-Phase 1 re-check: All gates remain PASS. No violations.

## Project Structure

### Documentation (this feature)

```text
specs/003-cluster-discover/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── action-contract.md  # Phase 1 output
└── checklists/
    └── requirements.md  # Spec quality checklist
```

### Source Code (repository root)

```text
trino-super-cli/
├── main.go                                # Updated: action dispatch, --action/--table flags, format routing
├── internal/
│   ├── action/
│   │   ├── action.go                      # NEW: action types, SQL generation, dispatch logic
│   │   ├── action_test.go                 # NEW: unit tests for SQL generation and validation
│   │   ├── scrape.go                      # NEW: scrape orchestration (multi-query traversal)
│   │   └── scrape_test.go                 # NEW: scrape unit tests
│   ├── config/
│   │   ├── config.go                      # Updated: --action flag, --table flag, relaxed --query requirement, table format
│   │   ├── config_test.go                 # Updated: action validation tests
│   │   └── config_merge_test.go           # Unchanged
│   ├── configfile/
│   │   ├── configfile.go                  # Unchanged
│   │   └── configfile_test.go             # Unchanged
│   ├── formatter/
│   │   ├── formatter.go                   # NEW: table and JSON output formatting
│   │   └── formatter_test.go              # NEW: formatter unit tests
│   ├── trino/
│   │   ├── client.go                      # Unchanged (actions reuse Execute)
│   │   ├── client_test.go                 # Unchanged
│   │   ├── types.go                       # Unchanged
│   │   └── types_test.go                  # Unchanged
│   └── version/
│       └── version.go                     # Unchanged
├── tests/
│   └── integration/
│       └── integration_test.go            # Updated: action integration tests
├── Makefile                               # Unchanged
├── go.mod                                 # Unchanged
└── .gitignore                             # Unchanged
```

**Structure Decision**: Two new packages keep concerns separated:
- `internal/action/` handles action logic: SQL generation, validation of
  required params per action, and scrape orchestration.
- `internal/formatter/` handles output rendering: table format via
  `text/tabwriter` and JSON format via existing `encoding/json`.
  The formatter is called from `main.go` for both action and query output.

  The existing `internal/trino/client.go` is unchanged — actions reuse
  `client.Execute()` to run their generated SQL.

## Complexity Tracking

> No violations. All principles satisfied with the simplest approach.
