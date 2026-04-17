# Implementation Plan: List Tables Comment Column

**Branch**: `006-list-tables-comment` | **Date**: 2026-04-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/006-list-tables-comment/spec.md`

## Summary

Add a Comment column to the `list-tables` action output, and ensure Comment appears as the last column in both `list-tables` and `describe` actions. The formatter currently sorts columns alphabetically (`sortedKeys`), which puts "Comment" before "Name" and "Type". A sort rule is needed to push "Comment" to the end.

## Technical Context

**Language/Version**: Go 1.22+
**Primary Dependencies**: Go standard library only
**Storage**: N/A
**Testing**: Go `testing` package, table-driven tests
**Target Platform**: Linux, macOS
**Project Type**: CLI tool
**Performance Goals**: N/A
**Constraints**: N/A
**Scale/Scope**: SQL query change + normalization + formatter sort rule

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | Minimal changes: one SQL column, one rename, one sort rule |
| II. CLI Excellence | PASS | Consistent Comment-last ordering across actions |
| III. Code Quality | PASS | Existing patterns extended, no new abstractions |
| IV. Test-Driven Development | PASS | Tests updated for new column and ordering |
| V. User Experience | PASS | Users see table/view documentation without extra commands |
| VI. Agent-Friendly Design | PASS | JSON output includes Comment field |

No violations. No complexity tracking needed.

## Project Structure

### Documentation (this feature)

```text
specs/006-list-tables-comment/
├── plan.md              # This file
├── spec.md              # Feature specification
├── research.md          # Phase 0 output
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
internal/
├── action/
│   ├── action.go        # EDIT: add table_comment to SQL, rename in normalizeColumns
│   └── action_test.go   # EDIT: update tests for new column and ordering
├── formatter/
│   ├── formatter.go     # EDIT: modify sortedKeys to put Comment last
│   └── formatter_test.go # EDIT: add test for Comment-last ordering
```

**Structure Decision**: Existing packages only, no new files.

## Complexity Tracking

> No violations to justify.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| N/A       | N/A        | N/A                                 |
