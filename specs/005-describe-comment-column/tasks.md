# Tasks: Describe Comment Column

**Input**: Design documents from `/specs/005-describe-comment-column/`
**Prerequisites**: plan.md (required), spec.md (required), research.md (optional)

**Tests**: Included per constitution principle IV (Test-Driven Development).

**Organization**: Single user story (US1), minimal scope.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1)
- Include exact file paths in descriptions

---

## Phase 1: Setup

**Purpose**: No new project structure needed — this is a single-line edit in an existing package.

No setup tasks required.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: No foundational tasks required — no new infrastructure needed.

---

## Phase 3: User Story 1 - View Column Comments in Describe Output (Priority: P1) MVP

**Goal**: Restore the Comment column in `--action describe` output so users can see column-level documentation from Trino.

**Independent Test**: Run `go run main.go --action describe --catalog X --schema Y --table Z --host ... --user ... --password ...` and verify Comment column appears in both table and JSON output formats.

### Implementation for User Story 1

- [x] T001 [US1] Remove `delete(row, "Comment")` from `normalizeColumns()` in `internal/action/action.go:141`
- [x] T002 [US1] Add test `TestNormalizeColumns_DescribePreservesComment` in `internal/action/action_test.go` to verify Comment is retained and Column is renamed to Name while Extra is still deleted

---

## Phase 4: Polish

- [x] T003 Run `go test ./...` and verify all tests pass

---

## Dependencies & Execution Order

### Task Dependencies

- T002 depends on T001 (test verifies the code change)
- T003 depends on T001, T002 (full suite verification)

### Execution Order

```
T001 → T002 → T003
```

---

## Implementation Strategy

### Single-pass delivery

1. T001: Remove the `delete(row, "Comment")` line
2. T002: Add test to prevent regression
3. T003: Verify full test suite
4. Done

---

## Notes

- This is a one-line deletion with a corresponding test addition
- No query changes, no formatter changes, no config changes needed
- The formatter already handles arbitrary columns via `mapRows`
