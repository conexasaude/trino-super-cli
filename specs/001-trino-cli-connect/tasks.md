# Tasks: Trino CLI Connection

**Input**: Design documents from `/specs/001-trino-cli-connect/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/cli-contract.md

**Tests**: Included — Constitution Principle IV (Test-Driven Development) and plan.md explicitly include unit test files (config_test.go, client_test.go, types_test.go) and integration tests.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- Project root: `trino-super-cli/`
- Source: `main.go`, `internal/` packages at repository root
- Tests: co-located `*_test.go` files per Go convention

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Initialize Go module (go.mod) and create project directory structure per plan: internal/config/, internal/trino/, internal/version/
- [x] T002 [P] Create .gitignore for Go project at repository root
- [x] T003 [P] Create Makefile with build, test, lint, install, ci targets at repository root

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core types and shared infrastructure that MUST be complete before ANY user story can be implemented

**CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Create internal/version/version.go with Version, GitCommit, BuildDate string variables for build-time ldflags injection
- [x] T005 [P] Create internal/trino/types.go with all Trino API response types: StatementResponse (ID, InfoURI, NextURI, Columns, Data, Error, Stats), Column (Name, Type), QueryError (Message, ErrorCode, ErrorName, ErrorType, ErrorLocation), ErrorLocation (LineNumber, ColumnNumber), QueryStats (State, ProcessedRows, WallTimeMillis)

**Checkpoint**: Foundation ready — user story implementation can now begin

---

## Phase 3: User Story 1 - Execute a Query and Get JSON Output (Priority: P1) MVP

**Goal**: A data engineer runs an ad-hoc SQL query against a Trino cluster and receives results as JSON in stdout

**Independent Test**: Provide all connection parameters and a valid SQL query to the CLI, verify JSON output appears on stdout

### Implementation for User Story 1

- [x] T006 [US1] Create Config struct with all CLI flags (Host, Port, SSL, Insecure, Catalog, Schema, User, Password, Query, Format) and implement flag parsing using Go standard library flag package in internal/config/config.go
- [x] T007 [US1] Implement Trino HTTP client in internal/trino/client.go: construct HTTP client with Basic Auth (user:password), TLS config (SSL/insecure), POST SQL as text/plain to /v1/statement with X-Trino-User/X-Trino-Source/X-Trino-Catalog/X-Trino-Schema headers, follow paginated nextUri protocol, aggregate all data pages into single result set, map positional data arrays to named-key JSON objects using Column metadata
- [x] T008 [US1] Implement main.go: parse config flags, read query from --query flag or stdin (mutually exclusive), execute query via Trino client, output JSON array to stdout, handle --version flag using version package
- [x] T009 [P] [US1] Write unit tests for config flag parsing, defaults, and query reading in internal/config/config_test.go
- [x] T010 [P] [US1] Write unit tests for Trino client using httptest.Server in internal/trino/client_test.go: test Basic Auth header, SSL behavior, paginated response handling, empty result set, data-to-JSON mapping
- [x] T011 [P] [US1] Write unit tests for Trino type conversions in internal/trino/types_test.go: test StatementResponse JSON unmarshalling, Column parsing, QueryError extraction

**Checkpoint**: At this point, User Story 1 should be fully functional — queries execute and JSON appears on stdout

---

## Phase 4: User Story 2 - Handle Connection and Query Errors Gracefully (Priority: P2)

**Goal**: The tool reports clear, actionable error messages to stderr and exits with the correct non-zero code for all failure scenarios

**Independent Test**: Provide invalid parameters (wrong credentials, unreachable host, bad SQL, missing flags) and verify error messages on stderr and exit codes

### Implementation for User Story 2

- [x] T012 [US2] Add config validation in internal/config/config.go: enforce required flags (host, user, password), query/stdin mutual exclusivity (exit code 2 if both or neither), format validation (only "json" supported), insecure-without-ssl warning
- [x] T013 [US2] Add DDL/DML detection and rejection in internal/trino/client.go: prefix check on trimmed uppercased SQL for INSERT, UPDATE, DELETE, CREATE, DROP, ALTER — print error to stderr with hint and return error
- [x] T014 [US2] Add connection error handling in internal/trino/client.go: catch connection refused and timeout errors, print actionable message with host:port and hint to verify Trino is running
- [x] T015 [US2] Add authentication error handling in internal/trino/client.go: detect HTTP 401 response, print authentication error with Trino error details and hint to verify credentials
- [x] T016 [US2] Add Trino query error handling in internal/trino/client.go: parse error response body (QueryError with message, errorCode, errorName, errorLocation), print formatted error with syntax position if available
- [x] T017 [US2] Update main.go with semantic exit codes: exit 0 on success, exit 1 on runtime errors (connection, auth, query), exit 2 on usage errors (missing/invalid flags); ensure all errors and diagnostics go to stderr only

**Checkpoint**: At this point, User Stories 1 AND 2 should both work — queries succeed with JSON output, and all error paths produce clear messages with correct exit codes

---

## Phase 5: User Story 3 - Validate and Guide Parameter Usage (Priority: P3)

**Goal**: A new user discovers all parameters and learns how to use the tool via --help and error messages

**Independent Test**: Run --help and verify all flags are documented with descriptions, defaults, and examples; run with no arguments and verify usage summary on stderr

### Implementation for User Story 3

- [x] T018 [US3] Implement custom flag.Usage function in main.go: grouped sections (Required Flags, Optional Flags, Meta Flags), flag descriptions with types and defaults, usage examples section with at least 3 examples covering basic query, SSL with catalog, and stdin pipe
- [x] T019 [US3] Add no-arguments behavior in main.go: when no flags are provided, print short usage summary to stderr and exit with code 2

**Checkpoint**: All user stories should now be independently functional — help, version, query execution, and error handling all work correctly

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: End-to-end validation and integration tests

- [x] T020 Validate all quickstart.md scenarios work end-to-end: build binary, test --query flag, test stdin pipe, test SSL, test --help, test --version
- [x] T021 [P] Write integration tests using os/exec in tests/integration/: build test binary, run with real flag combinations, verify stdout JSON, stderr errors, and exit codes

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Foundational phase completion
- **User Story 2 (Phase 4)**: Depends on US1 completion (adds error handling to client and config created in US1)
- **User Story 3 (Phase 5)**: Depends on Foundational phase (version package); can proceed in parallel with US2 if needed
- **Polish (Phase 6)**: Depends on all user stories being complete

### User Story Dependencies

- **US1 (P1)**: Can start after Foundational (Phase 2) — no dependencies on other stories
- **US2 (P2)**: Depends on US1 — adds error handling and validation to client and config files created in US1
- **US3 (P3)**: Can start after Foundational (Phase 2) — independent of US1/US2 (only needs version package and flag definitions)

### Within Each User Story

- Models/structs before client logic
- Client logic before main.go wiring
- Unit tests can be written in parallel (different files)
- Integration tests after all implementation is complete

### Parallel Opportunities

- T002 + T003: .gitignore and Makefile (different files)
- T004 + T005: version.go and types.go (different packages)
- T009 + T010 + T011: all test files (different files, no dependencies between them)
- T018 + T019: can be done together since both edit main.go but different sections

---

## Parallel Example: Phase 2

```bash
# Launch foundational tasks together:
Task: "Create internal/version/version.go with ldflags variables"
Task: "Create internal/trino/types.go with Trino API response types"
```

## Parallel Example: User Story 1

```bash
# After T006-T008 (implementation) are complete, launch all tests together:
Task: "Write unit tests for config in internal/config/config_test.go"
Task: "Write unit tests for client in internal/trino/client_test.go"
Task: "Write unit tests for types in internal/trino/types_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001-T003)
2. Complete Phase 2: Foundational (T004-T005)
3. Complete Phase 3: User Story 1 (T006-T011)
4. **STOP and VALIDATE**: Build binary, run query against Trino, verify JSON output
5. Can ship/use at this point

### Incremental Delivery

1. Setup + Foundational → Foundation ready
2. Add US1 → Test independently → Working CLI (MVP!)
3. Add US2 → Test independently → Robust error handling
4. Add US3 → Test independently → Great help experience
5. Polish → Full quality validation
6. Each story adds value without breaking previous stories
