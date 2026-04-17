# Tasks: Trino Config File

**Input**: Design documents from `/specs/002-config-file/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/config-contract.md

**Tests**: Included — Constitution Principle IV (Test-Driven Development) and plan.md explicitly include unit tests and integration tests.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- Project root: `trino-super-cli/`
- Source: `main.go`, `internal/` packages at repository root
- Tests: co-located `*_test.go` files per Go convention
- Integration tests: `tests/integration/`

---

## Phase 1: Setup (No new infrastructure needed)

**Purpose**: This feature extends the existing project. No new project setup required.

No setup tasks — project structure already exists from feature 001.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The config file parser is a shared component needed by all user stories

**CRITICAL**: No user story work can begin until this phase is complete

- [x] T001 Create internal/configfile/configfile.go: implement ParseFile(path string) (map[string]string, error) that reads a key=value properties file using bufio.Scanner, skips blank lines and # comments, splits each line on first = via strings.SplitN, returns map of keys to values, and returns ParseError for malformed lines (no = sign) with file path and line number
- [x] T002 Create internal/configfile/configfile.go: add ValidateKeys(props map[string]string) function that checks each key against known keys (host, port, ssl, insecure, catalog, schema, user, password, format), prints warnings to stderr for unknown keys (including "query"), and returns the validated map
- [x] T003 [P] Create internal/configfile/configfile_test.go: unit tests for ParseFile covering valid file, comments and blank lines, empty values (key=), malformed line (no =), nonexistent file, type coercion helpers for port (int) and ssl/insecure (bool)

**Checkpoint**: Config file parser ready — user story implementation can begin

---

## Phase 3: User Story 1 - Load Connection Settings from a Config File (Priority: P1) MVP

**Goal**: A user creates a config file with connection details and the tool reads it automatically, eliminating repetitive flag passing

**Independent Test**: Create a config file with valid settings, run CLI with only --query, verify successful connection using file values

### Implementation for User Story 1

- [x] T004 [US1] Add --config string flag and ConfigFile field to Config struct in internal/config/config.go
- [x] T005 [US1] Add DefaultConfigPath() function in internal/config/config.go that returns ~/.config/trino-super-cli/config.properties using os.UserHomeDir()
- [x] T006 [US1] Add MergeFromFile(path string) error method to Config struct in internal/config/config.go: determine config path (--config flag > default path > skip if neither exists), call configfile.ParseFile, apply file values only for fields not explicitly set via CLI flags using a flagsSet tracking map populated during ParseFlags, handle type coercion (port string→int, ssl/insecure string→bool), return error if --config file is missing/unreadable (exit code 2)
- [x] T007 [US1] Update ParseFlags in internal/config/config.go to track which flags were explicitly set by the user (return a flagsSet map alongside Config) so MergeFromFile knows which fields to skip
- [x] T008 [US1] Update main.go run() function: call cfg.MergeFromFile() after ParseFlags and before Validate
- [x] T009 [P] [US1] Write unit tests for MergeFromFile in internal/config/config_test.go: test file values applied for unset flags, test --config flag overrides default path, test missing default file is silent, test missing --config file returns error, test type coercion (port, ssl, insecure)
- [x] T010 [P] [US1] Write integration tests for config file loading in tests/integration/integration_test.go: test successful query using config file, test partial config file (some values from file, some from flags), test no config file with all flags still works

**Checkpoint**: At this point, User Story 1 should be fully functional — config file is read and merged with CLI flags

---

## Phase 4: User Story 2 - CLI Flags Override Config File Values (Priority: P2)

**Goal**: A user overrides specific config file values via CLI flags for one-off changes without editing the file

**Independent Test**: Create a config file with one set of values, override specific fields via CLI flags, verify overrides take effect

### Implementation for User Story 2

- [x] T011 [US2] Verify and test precedence: CLI flags > config file > built-in defaults in internal/config/config_test.go: test host override (--host flag overrides file), test user override (--user flag overrides file), test partial override (user from flag, password from file), test ssl from file when flag not set
- [x] T012 [US2] Add MergeFromFile edge case handling in internal/config/config.go: empty values in config file (key=) treated as unset, boolean coercion rejects invalid values (not true/false), port coercion rejects non-numeric values

**Checkpoint**: At this point, User Stories 1 AND 2 should both work — config file loads correctly and CLI flags properly override file values

---

## Phase 5: User Story 3 - Validate and Guide Config File Usage (Priority: P3)

**Goal**: A user receives clear guidance when the config file has errors and discovers config file usage via --help

**Independent Test**: Provide malformed config file and verify error messages; check --help documents config file

### Implementation for User Story 3

- [x] T013 [US3] Add malformed file error handling in internal/configfile/configfile.go: ParseError type with Path, Line, Content fields and Error() method returning formatted message like "malformed config line in /path/to/file:3: \"bad line\""
- [x] T014 [US3] Update printHelp function in main.go: add Configuration section documenting --config flag and default path, add Config File section documenting format, supported keys, and precedence rules (CLI flags > file > defaults)
- [x] T015 [P] [US3] Write unit tests for error handling in internal/configfile/configfile_test.go: test malformed line error message includes file path and line number, test unknown key warning message, test query key produces specific warning
- [x] T016 [P] [US3] Write integration tests for config file errors in tests/integration/integration_test.go: test malformed config file produces error on stderr with line number, test --config with nonexistent file produces exit code 2

**Checkpoint**: All user stories should now be independently functional — config file loading, override behavior, and error handling all work correctly

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: End-to-end validation

- [x] T017 Validate all quickstart.md scenarios work end-to-end: create config file, run with only --query, override with flags, test --config flag, test malformed file error
- [x] T018 [P] Run full test suite (go test ./...) and verify no regressions in existing tests from feature 001

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No tasks — project exists
- **Foundational (Phase 2)**: No dependencies — can start immediately
- **User Story 1 (Phase 3)**: Depends on Phase 2 (parser must exist)
- **User Story 2 (Phase 4)**: Depends on Phase 3 (merge logic must exist to test precedence)
- **User Story 3 (Phase 5)**: Depends on Phase 2 for parser errors; can run in parallel with US2 if needed
- **Polish (Phase 6)**: Depends on all user stories being complete

### User Story Dependencies

- **US1 (P1)**: Depends on Phase 2 (configfile parser) — core config file loading
- **US2 (P2)**: Depends on US1 (needs merge logic to test override behavior)
- **US3 (P3)**: Depends on Phase 2 (error types) — can proceed in parallel with US1/US2 for help text updates

### Within Each User Story

- Parser before merge logic
- Merge logic before main.go wiring
- Unit tests can be written in parallel (different files)
- Integration tests after all implementation is complete

### Parallel Opportunities

- T003 + T009 + T010: all test files (different files, no dependencies between them)
- T015 + T016: US3 test files (different test scopes)
- T017 + T018: polish tasks (validation, can run together)

---

## Parallel Example: Phase 2

```bash
# After T001-T002 (parser implementation), launch tests in parallel:
Task: "Write unit tests for configfile parser in internal/configfile/configfile_test.go"
```

## Parallel Example: User Story 1

```bash
# After T004-T008 (implementation), launch all tests together:
Task: "Write merge tests in internal/config/config_test.go"
Task: "Write integration tests in tests/integration/integration_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 2: Foundational (T001-T003) — config file parser
2. Complete Phase 3: User Story 1 (T004-T010) — load and merge config
3. **STOP and VALIDATE**: Create config file, run with only --query, verify connection
4. Can ship/use at this point

### Incremental Delivery

1. Parser (Phase 2) → Foundation ready
2. Add US1 (Phase 3) → Config file loading works (MVP!)
3. Add US2 (Phase 4) → Override behavior verified
4. Add US3 (Phase 5) → Great error messages and help
5. Polish (Phase 6) → Full quality validation
6. Each story adds value without breaking previous stories
