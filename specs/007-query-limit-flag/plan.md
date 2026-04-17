# Implementation Plan: Query Limit Flag

**Branch**: `007-query-limit-flag` | **Date**: 2026-04-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/007-query-limit-flag/spec.md`

## Summary

Add a `--limit` flag (default 200) that appends `LIMIT N` to user-provided queries in `--query` mode. Actions are unaffected. Queries that already contain a LIMIT clause are not modified.

## Technical Context

**Language/Version**: Go 1.22+
**Primary Dependencies**: Go standard library only
**Storage**: N/A
**Testing**: Go `testing` package, table-driven tests
**Target Platform**: Linux, macOS
**Project Type**: CLI tool
**Performance Goals**: N/A
**Constraints**: N/A
**Scale/Scope**: 3 files changed (config, main, config test)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | One new flag, one string append, one existing-LIMIT check |
| II. CLI Excellence | PASS | New `--limit` flag with sensible default (200) |
| III. Code Quality | PASS | Minimal change in existing flow |
| IV. Test-Driven Development | PASS | Tests for flag parsing, LIMIT detection, and integration |
| V. User Experience | PASS | Prevents accidental huge result sets |
| VI. Agent-Friendly Design | PASS | Bounded output by default aids agent consumption |

No violations. No complexity tracking needed.

## Project Structure

### Documentation (this feature)

```text
specs/007-query-limit-flag/
├── plan.md              # This file
├── spec.md              # Feature specification
├── research.md          # Phase 0 output
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
internal/
├── config/
│   ├── config.go        # EDIT: add Limit field to Config, parse --limit flag
│   └── config_test.go   # EDIT: add tests for --limit flag and validation
main.go                   # EDIT: apply limit to query before execution
```

**Structure Decision**: Existing files only. No new files needed.

## Complexity Tracking

> No violations to justify.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| N/A       | N/A        | N/A                                 |
