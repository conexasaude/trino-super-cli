# Tasks: Query Limit Flag

**Input**: Design documents from `/specs/007-query-limit-flag/`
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

## Phase 3: User Story 1 - Limit Query Results (Priority: P1) MVP

**Goal**: Add `--limit` flag (default 200) that appends `LIMIT N` to queries in `--query` mode. Actions are unaffected. Existing LIMIT clauses are preserved.

**Independent Test**: Run `--query "SELECT * FROM table" --limit 10` and verify only 10 rows max. Run without `--limit` and verify 200 rows max. Run `--action list-tables` and verify no LIMIT is added.

### Implementation for User Story 1

- [x] T001 [US1] Add `Limit int` field to Config struct and parse `--limit` flag with default 200 in `internal/config/config.go`
- [x] T002 [US1] Add `--limit` validation in `Validate()` to reject negative values in `internal/config/config.go`
- [x] T003 [US1] Add `applyLimit(query string, limit int) string` helper in `main.go` that appends ` LIMIT N` if query does not already contain LIMIT (case-insensitive check)
- [x] T004 [US1] Call `applyLimit()` in `runQuery()` before `client.Execute()` in `main.go`
- [x] T005 [US1] Update `printHelp()` in `main.go` to document the `--limit` flag
- [x] T006 [US1] Add test `TestParseFlags_LimitDefault` in `internal/config/config_test.go` to verify default is 200
- [x] T007 [US1] Add test `TestParseFlags_LimitCustom` in `internal/config/config_test.go` to verify custom limit value
- [x] T008 [US1] Add test `TestApplyLimit_AppendsLimit` in `main.go` test file to verify LIMIT is appended to queries without it
- [x] T009 [US1] Add test `TestApplyLimit_SkipsExistingLimit` in `main.go` test file to verify queries with existing LIMIT are not modified

---

## Phase 4: Polish

- [x] T010 Run `go test ./...` and verify all tests pass

---

## Dependencies & Execution Order

### Task Dependencies

- T002 depends on T001 (validation uses the new field)
- T003 depends on T001 (needs the Limit value)
- T004 depends on T003 (uses the helper)
- T006, T007 depend on T001, T002
- T008, T009 depend on T003
- T010 depends on all previous tasks

### Execution Order

```
T001 → T002 → T003 → T004 → T005 → T006 → T007 → T008 → T009 → T010
```

### Parallel Opportunities

- T006, T007 can run in parallel (same file but independent test functions)
- T008, T009 can run in parallel with T006, T007 (different files)

---

## Implementation Strategy

### Single-pass delivery

1. T001-T002: Add Limit to Config struct with parsing and validation
2. T003-T004: Add applyLimit helper and wire it into runQuery
3. T005: Update help text
4. T006-T009: Add tests
5. T010: Verify full suite
6. Done

---

## Notes

- The limit only applies to `--query` mode, not to `--action` mode (per spec FR-003)
- Queries with existing LIMIT clauses are not modified (per spec FR-004)
- Default limit of 200 prevents accidental large result sets
- The `applyLimit` function uses case-insensitive `strings.Contains(strings.ToUpper(query), "LIMIT")` for existing-LIMIT detection
