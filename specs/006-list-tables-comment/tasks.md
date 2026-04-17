# Tasks: List Tables Comment Column

**Input**: Design documents from `/specs/006-list-tables-comment/`
**Prerequisites**: plan.md (required), spec.md (required), research.md (optional)

**Tests**: Included per constitution principle IV (Test-Driven Development).

**Organization**: Single user story (US1), minimal scope.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1)
- Include exact file paths in descriptions

---

## Phase 1: Setup

No setup tasks required — existing project structure only.

---

## Phase 2: Foundational

No foundational tasks required.

---

## Phase 3: User Story 1 - Comment Column in List Tables with Correct Ordering (Priority: P1) MVP

**Goal**: Add Comment column to `list-tables` output and ensure Comment appears last in both `list-tables` and `describe` table output.

**Independent Test**: Run `--action list-tables` and `--action describe` and verify Comment is present as the last column in both outputs.

### Implementation for User Story 1

- [x] T001 [US1] Add `table_comment` to the list-tables SQL query in `GenerateSQL()` in `internal/action/action.go:81-84`
- [x] T002 [US1] Add `table_comment` → `Comment` renaming in the ListTables case of `normalizeColumns()` in `internal/action/action.go:122-133`
- [x] T003 [US1] Modify `sortedKeys()` in `internal/formatter/formatter.go:56-63` to sort "Comment" last while keeping other keys alphabetically sorted
- [x] T004 [US1] Update `TestGenerateSQL_ListTables` in `internal/action/action_test.go:60-69` to expect `table_comment` in the SQL query
- [x] T005 [US1] Add test `TestNormalizeColumns_ListTablesPreservesComment` in `internal/action/action_test.go` to verify `table_comment` is renamed to Comment
- [x] T006 [US1] Add test `TestSortedKeys_CommentLast` in `internal/formatter/formatter_test.go` to verify Comment appears after Name and Type

---

## Phase 4: Polish

- [x] T007 Run `go test ./...` and verify all tests pass

---

## Dependencies & Execution Order

### Task Dependencies

- T002 depends on T001 (renaming the column that the new SQL returns)
- T004, T005 depend on T001, T002 (tests verify the code changes)
- T006 depends on T003 (test verifies the formatter change)
- T007 depends on all previous tasks

### Execution Order

```
T001 → T002 → T003 → T004 → T005 → T006 → T007
```

### Parallel Opportunities

- T004, T005, T006 can run in parallel after their respective code changes (T001+T002, T003)

---

## Implementation Strategy

### Single-pass delivery

1. T001: Add `table_comment` to SQL query
2. T002: Rename `table_comment` → `Comment` in normalizeColumns
3. T003: Fix formatter column ordering (Comment last)
4. T004-T006: Add/update tests
5. T007: Verify full suite
6. Done

---

## Notes

- The formatter change (T003) fixes Comment ordering for both `list-tables` and `describe` actions
- No changes needed to `describe` action code — it already preserves Comment from feature 005
- JSON output ordering is not guaranteed (JSON objects are unordered by spec), but Go's `json.MarshalIndent` will output keys in alphabetical order unless explicitly controlled. The Comment-last rule in `sortedKeys` only affects table output. JSON consumers should not rely on key order.
