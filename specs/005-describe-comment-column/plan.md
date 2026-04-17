# Implementation Plan: Describe Comment Column

**Branch**: `005-describe-comment-column` | **Date**: 2026-04-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/005-describe-comment-column/spec.md`

## Summary

Restore the Comment column in `--action describe` output. The Trino `SHOW COLUMNS` query already returns Comment data, but `normalizeColumns()` in `action.go` explicitly deletes it. The fix is to remove that single `delete(row, "Comment")` line.

## Technical Context

**Language/Version**: Go 1.22+
**Primary Dependencies**: Go standard library only
**Storage**: N/A
**Testing**: Go `testing` package, table-driven tests
**Target Platform**: Linux, macOS
**Project Type**: CLI tool
**Performance Goals**: N/A (single-row change, no perf impact)
**Constraints**: N/A
**Scale/Scope**: Single line deletion + test update

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | One-line deletion, no new code paths |
| II. CLI Excellence | PASS | Both table and JSON formats already handle arbitrary columns via `mapRows` and formatter |
| III. Code Quality | PASS | Removing dead code (a deletion that suppressed useful data) |
| IV. Test-Driven Development | PASS | Test update required for `normalizeColumns` |
| V. User Experience | PASS | Users gain column documentation visibility |
| VI. Agent-Friendly Design | PASS | JSON output will now include Comment field |

No violations. No complexity tracking needed.

## Project Structure

### Documentation (this feature)

```text
specs/005-describe-comment-column/
├── plan.md              # This file
├── spec.md              # Feature specification
├── research.md          # Phase 0 output (minimal)
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
internal/
├── action/
│   ├── action.go        # EDIT: remove delete(row, "Comment") on line 141
│   └── action_test.go   # EDIT: add test for Comment preservation in describe
```

**Structure Decision**: Single existing package, no structural changes.

## Complexity Tracking

> No violations to justify.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| N/A       | N/A        | N/A                                 |
