# Implementation Plan: Trino CLI Connection

**Branch**: `001-trino-cli-connect` | **Date**: 2026-04-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `specs/001-trino-cli-connect/spec.md`

## Summary

Build a single-binary Go CLI tool that connects to a Trino cluster via
the REST API, executes SELECT and utility SQL queries, and outputs
results as JSON to stdout. Designed for both human and AI agent use
with rich help, structured error messages, and zero external
dependencies beyond the Go standard library.

## Technical Context

**Language/Version**: Go 1.22+
**Primary Dependencies**: Go standard library only (net/http,
encoding/json, flag, crypto/tls)
**Storage**: N/A
**Testing**: Go testing package + httptest.Server for HTTP mocking +
os/exec for integration tests
**Target Platform**: Linux, macOS (static binary)
**Project Type**: CLI (single-command tool)
**Performance Goals**: <2s for simple queries on local Trino; handle
large result sets via pagination
**Constraints**: Single static binary, no runtime dependencies, zero
external Go dependencies
**Scale/Scope**: Single user, single query per invocation, designed
for automated agent usage

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | Single binary, stdlib only, ~4 source files |
| II. CLI Excellence | PASS | Unix conventions, JSON output, --help with examples, semantic exit codes |
| III. Code Quality | PASS | Go idioms, explicit errors, doc comments on exports |
| IV. Test-Driven Development | PASS | Unit tests with httptest, integration tests with binary exec |
| V. User Experience | PASS | Actionable errors with hints, zero-config defaults, rich help |
| VI. Agent-Friendly Design | PASS | JSON output, no interactive prompts, stable exit codes |

Post-Phase 1 re-check: All gates remain PASS. No violations.

## Project Structure

### Documentation (this feature)

```text
specs/001-trino-cli-connect/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── cli-contract.md  # Phase 1 output
└── checklists/
    └── requirements.md  # Spec quality checklist
```

### Source Code (repository root)

```text
trino-super-cli/
├── main.go                        # Entry point, flag parsing, help
├── internal/
│   ├── config/
│   │   ├── config.go              # Config struct, flag parsing, validation
│   │   └── config_test.go         # Flag parsing and validation tests
│   ├── trino/
│   │   ├── client.go              # HTTP client, pagination, auth
│   │   ├── client_test.go         # Client tests with httptest
│   │   ├── types.go               # StatementResponse, Column, QueryError, etc.
│   │   └── types_test.go          # Type conversion tests
│   └── version/
│       └── version.go             # Build-time version via ldflags
├── Makefile                       # build, test, lint targets
├── go.mod
├── go.sum
└── .gitignore
```

**Structure Decision**: Flat main.go with internal/ packages. No cmd/
subdirectory needed for a single-binary tool. No pkg/ directory since
there are no public libraries. Follows Go community conventions for
small CLI projects.

## Complexity Tracking

> No violations. All principles satisfied with the simplest approach.
