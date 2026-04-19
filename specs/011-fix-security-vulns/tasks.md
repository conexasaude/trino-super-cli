# Tasks: Fix Security Vulnerabilities & Bugs

**Input**: Design documents from `/specs/011-fix-security-vulns/`
**Prerequisites**: plan.md (required), spec.md (required), research.md (required)

**Tests**: Not explicitly requested in the spec, but the constitution (Principle IV) requires unit tests for all changes. Tests are included.

**Organization**: Tasks grouped by user story. Each story is independently implementable and testable.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2)
- Include exact file paths in descriptions

---

## Phase 1: Setup

**Purpose**: Add the shared `Timeout` field to Config — required by US2 (HTTP timeout) and must exist before `NewClient` can accept the parameter.

- [X] T001 Add `Timeout int` field to `Config` struct in `internal/config/config.go`
- [X] T002 Add `--timeout` flag with default 60 to `ParseFlags` in `internal/config/config.go`
- [X] T003 [P] Add `TRINO_TIMEOUT` handling in `MergeFromEnv` in `internal/config/config.go`
- [X] T004 [P] Add `timeout` key to `knownKeys` and `MergeFromFile` in `internal/config/config.go`
- [X] T005 Update `NewClient` signature to accept `timeout int` parameter in `internal/trino/client.go`
- [X] T006 Update `NewClient` call site to pass `cfg.Timeout` in `main.go`

---

## Phase 2: Foundational

**Purpose**: No blocking prerequisites — all user stories can begin after Phase 1.

**Checkpoint**: Setup complete — user story implementation can begin in parallel.

---

## Phase 3: User Story 1 - SQL Injection Protection (Priority: P1)

**Goal**: All SQL identifiers (catalog, schema, table names) are properly double-quoted before interpolation into queries, preventing SQL injection.

**Independent Test**: Run `--action list-schemas --catalog "my; DROP TABLE x;--"` and verify the query uses a quoted identifier. Run existing tests to verify no regression.

### Implementation

- [X] T007 [US1] Add `quoteIdent(s string) string` helper function in `internal/action/action.go`
- [X] T008 [US1] Update `GenerateSQL` to use `quoteIdent` for all identifiers in `internal/action/action.go`
- [X] T009 [US1] Update all 3 SQL queries in `RunScrape` to use `quoteIdent` in `internal/action/scrape.go`
- [X] T010 [US1] Add `quoteLit(s string) string` helper for single-quoted string values (e.g., `table_schema` WHERE clause) in `internal/action/action.go`
- [X] T011 [US1] Update the `information_schema.tables` query to use `quoteLit` for the schema value in `internal/action/action.go`
- [X] T012 [US1] Update the `information_schema.tables` query in `RunScrape` to use `quoteLit` for the schema value in `internal/action/scrape.go`

### Tests

- [X] T013 [P] [US1] Add table-driven tests for `quoteIdent` covering special chars, spaces, embedded quotes, empty string in `internal/action/action_test.go`
- [X] T014 [P] [US1] Add table-driven tests for `quoteLit` covering single quotes, normal values in `internal/action/action_test.go`
- [X] T015 [US1] Add tests for `GenerateSQL` verifying quoted output for each action type in `internal/action/action_test.go`
- [X] T016 [US1] Add tests for `RunScrape` verifying quoted SQL is generated in `internal/action/scrape_test.go`

**Checkpoint**: SQL injection protection complete. All identifier quoting working. Existing tests pass.

---

## Phase 4: User Story 2 - HTTP Client Timeout (Priority: P1)

**Goal**: HTTP client has a configurable timeout (default 60s) so the CLI never hangs indefinitely.

**Independent Test**: Point CLI at a non-responsive port and verify it times out with a clear error message.

### Implementation

- [X] T017 [US2] Set `http.Client.Timeout` using `time.Duration(timeout) * time.Second` in `NewClient` in `internal/trino/client.go`
- [X] T018 [US2] Add `time` import and use timeout in `internal/trino/client.go`

### Tests

- [X] T019 [US2] Add test for timeout config merge from `TRINO_TIMEOUT` env var in `internal/config/config_test.go`
- [X] T020 [US2] Add test for timeout config merge from config file `timeout` key in `internal/config/config_test.go`
- [X] T021 [US2] Add test verifying HTTP client timeout is set correctly via `NewClient` in `internal/trino/client_test.go`

**Checkpoint**: HTTP timeout working. CLI no longer hangs on unresponsive servers.

---

## Phase 5: User Story 3 - Plaintext Credential Warning (Priority: P2)

**Goal**: Users are warned when sending credentials over unencrypted HTTP.

**Independent Test**: Run any command with `--password` and without `--ssl` and verify warning appears on stderr.

### Implementation

- [X] T022 [US3] Add plaintext credential warning after config validation in `main.go`

### Tests

- [X] T023 [P] [US3] Add test verifying warning is printed when `--password` without `--ssl` in `main_test.go`
- [X] T024 [P] [US3] Add test verifying no warning when `--password` with `--ssl` in `main_test.go`

**Checkpoint**: Plaintext credential warning working. Users alerted to insecure connections.

---

## Phase 6: User Story 4 - Restricted Environment Variable Expansion (Priority: P2)

**Goal**: Config file variable expansion is restricted to `TRINO_*` prefixed variables only.

**Independent Test**: Create a config file with `${HOME}` and `${TRINO_HOST}` and verify only the latter expands.

### Implementation

- [X] T025 [US4] Replace `os.ExpandEnv` with custom `expandTrinoVars` function in `internal/configfile/configfile.go`

### Tests

- [X] T026 [P] [US4] Add test verifying `TRINO_*` variables expand correctly in `internal/configfile/configfile_test.go`
- [X] T027 [P] [US4] Add test verifying non-`TRINO_*` variables produce a warning and remain unexpanded in `internal/configfile/configfile_test.go`

**Checkpoint**: Env var expansion restricted. No credential exfiltration via config files.

---

## Phase 7: User Story 5 - Pagination Safety Limit (Priority: P2)

**Goal**: Pagination loop stops after 1000 pages to prevent unbounded memory growth.

**Independent Test**: Mock a client returning many paginated responses and verify it stops at the limit.

### Implementation

- [X] T028 [US5] Add `maxPages` constant and page counter to pagination loop in `Client.Execute` in `internal/trino/client.go`

### Tests

- [X] T029 [US5] Add test verifying pagination stops at `maxPages` with clear error message in `internal/trino/client_test.go`
- [X] T030 [US5] Add test verifying normal pagination completes within limit in `internal/trino/client_test.go`

**Checkpoint**: Pagination safety limit working. No unbounded memory growth.

---

## Phase 8: User Story 6 - DDL/DML Detection Accuracy (Priority: P3)

**Goal**: DDL/DML detection uses word-boundary matching to avoid false positives.

**Independent Test**: Run `--query "SELECT * FROM deleted_items"` and verify it is not rejected.

### Implementation

- [X] T031 [US6] Update `isDDLorDML` to check word boundary after keyword in `internal/trino/client.go`

### Tests

- [X] T032 [P] [US6] Add table-driven tests for `isDDLorDML` covering false positives (`deleted_items`, `alter_ego`) and true positives in `internal/trino/client_test.go`

**Checkpoint**: DDL/DML detection accurate. No false positives on valid queries.

---

## Phase 9: User Story 7 - LIMIT Clause Detection Accuracy (Priority: P3)

**Goal**: LIMIT detection uses regex word-boundary matching to avoid false positives from string literals.

**Independent Test**: Run query with `'speed limit'` in a WHERE clause and verify default LIMIT is still appended.

### Implementation

- [X] T033 [US7] Replace `strings.Contains(strings.ToUpper(query), "LIMIT")` with `regexp.MustCompile(`(?i)\bLIMIT\s+\d+`)` in `main.go`
- [X] T034 [US7] Add `regexp` import in `main.go`

### Tests

- [X] T035 [P] [US7] Add table-driven tests for `applyLimit` covering string literal false positives, existing LIMIT, no LIMIT in `main_test.go`

**Checkpoint**: LIMIT detection accurate. No false positives from string literals.

---

## Phase 10: User Story 8 - Panic Guard in Error Message (Priority: P3)

**Goal**: `UnsupportedStatementError.Error()` handles empty/whitespace query strings without panicking.

**Independent Test**: Construct `UnsupportedStatementError{Query: ""}` and call `Error()` — verify no panic.

### Implementation

- [X] T036 [US8] Add bounds check for empty `parts` slice in `UnsupportedStatementError.Error()` in `internal/trino/client.go`

### Tests

- [X] T037 [P] [US8] Add test for empty query string returning "unknown" in `internal/trino/client_test.go`
- [X] T038 [P] [US8] Add test for whitespace-only query string returning "unknown" in `internal/trino/client_test.go`

**Checkpoint**: Panic guard working. No panics on edge-case error messages.

---

## Phase 11: Polish & Cross-Cutting Concerns

**Purpose**: Final validation and cleanup across all user stories.

- [X] T039 Run `go test ./...` and verify all tests pass
- [X] T040 Run `go vet ./...` and verify no warnings
- [X] T041 Update `--help` text in `main.go` to include `--timeout` flag documentation
- [X] T042 Add `timeout` to help text and examples in `main.go` `printHelp`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: None needed (empty phase)
- **User Stories (Phase 3–10)**: All depend on Phase 1 completion. Stories 3–10 are independent of each other. Stories 1 and 2 are independent of each other.
- **Polish (Phase 11)**: Depends on all desired user stories being complete

### User Story Dependencies

- **US1 (SQL Injection)**: Depends on Phase 1 only. No cross-story dependencies.
- **US2 (HTTP Timeout)**: Depends on Phase 1 only. No cross-story dependencies.
- **US3 (Plaintext Warning)**: Independent. Can start any time.
- **US4 (Restricted Env Vars)**: Independent. Can start any time.
- **US5 (Pagination Limit)**: Independent. Can start any time.
- **US6 (DDL/DML)**: Independent. Can start any time.
- **US7 (LIMIT Detection)**: Independent. Can start any time.
- **US8 (Panic Guard)**: Independent. Can start any time.

### Parallel Opportunities

- T003 and T004 can run in parallel (different sections of config.go but same file — apply sequentially)
- T013, T014 can run in parallel (test functions in same file but independent)
- T023, T024 can run in parallel
- T026, T027 can run in parallel
- T032, T035, T037, T038 can run in parallel (all independent test files)
- After Phase 1: US3, US4, US5, US6, US7, US8 can all be worked on in parallel

---

## Parallel Example: User Stories 3–8

```bash
# These can all be done simultaneously (different files):
Task: T022 - Plaintext warning in main.go
Task: T025 - Restricted env vars in configfile.go
Task: T028 - Pagination limit in client.go
Task: T031 - DDL/DML detection in client.go
Task: T033 - LIMIT detection in main.go
Task: T036 - Panic guard in client.go
```

---

## Implementation Strategy

### MVP First (User Stories 1 + 2)

1. Complete Phase 1: Setup (add Timeout to Config + NewClient)
2. Complete Phase 3: US1 — SQL injection protection
3. Complete Phase 4: US2 — HTTP timeout
4. **STOP and VALIDATE**: Run `go test ./...`, verify no regression
5. These are the two P1/critical fixes

### Incremental Delivery

1. Setup → US1 + US2 (P1 critical fixes) → validate
2. US3 + US4 + US5 (P2 fixes) → validate
3. US6 + US7 + US8 (P3 fixes) → validate
4. Polish → final validation
