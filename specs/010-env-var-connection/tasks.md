# Tasks: Environment Variable Connection Configuration

**Input**: Design documents from `/specs/010-env-var-connection/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/

**Tests**: Included per constitution principle IV (Test-Driven Development) — tests written before or alongside implementation.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Phase 1: Setup

**Purpose**: No structural setup needed — this feature modifies existing packages only.

No setup tasks required. The project structure is already in place.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented.

No foundational tasks required. The existing `Config` struct, `flagsSet` tracking, and `MergeFromFile` pattern provide all the infrastructure needed. Each user story builds directly on these existing mechanisms.

**Checkpoint**: Foundation already exists — proceed directly to user stories.

---

## Phase 3: User Story 1 - Connect Using Only Environment Variables (Priority: P1) 🎯 MVP

**Goal**: Users can set TRINO_HOST, TRINO_USER, TRINO_PASSWORD environment variables and run the CLI with no connection flags.

**Independent Test**: Export TRINO_HOST, TRINO_USER, TRINO_PASSWORD, run `trino-super-cli --query "SELECT 1"` with no connection flags — query executes successfully.

### Tests for User Story 1

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T001 [US1] Add table-driven tests for MergeFromEnv in internal/config/config_merge_test.go: test that TRINO_HOST, TRINO_USER, TRINO_PASSWORD are read when flags are not set; test that flags take precedence; test that empty env vars are treated as unset
- [x] T002 [US1] Add tests for env var validation errors in internal/config/config_test.go: test invalid TRINO_PORT (non-numeric), invalid TRINO_SSL (non-boolean)

### Implementation for User Story 1

- [x] T003 [US1] Add MergeFromEnv(fset *flagsSet) error method to Config struct in internal/config/config.go: read TRINO_HOST, TRINO_USER, TRINO_PASSWORD, TRINO_PORT, TRINO_SSL, TRINO_INSECURE, TRINO_CATALOG, TRINO_SCHEMA, TRINO_FORMAT via os.Getenv; skip fields already set by flags; treat empty strings as unset; validate port/ssl/insecure values with same rules as MergeFromFile
- [x] T004 [US1] Wire MergeFromEnv into precedence chain in main.go: insert cfg.MergeFromEnv(fset) call between ParseFlags and MergeFromFile
- [x] T005 [US1] Update Validate() error message in internal/config/config.go: change missing-required format from `--host, --user, --password` to `--host (or TRINO_HOST), --user (or TRINO_USER), --password (or TRINO_PASSWORD)`
- [x] T006 [US1] Update printHelp() in main.go: add Environment Variables section documenting all TRINO_* vars and update Config File section to mention ${VAR} expansion syntax

**Checkpoint**: User Story 1 complete. Users can connect using only TRINO_* environment variables. Run tests with `go test ./internal/config/...` to verify.

---

## Phase 4: User Story 2 - Environment Variables in Config File (Priority: P2)

**Goal**: Users can use `${TRINO_HOST}` syntax in config.properties to reference environment variables, enabling shared config templates.

**Independent Test**: Write a config.properties with `host=${TRINO_HOST}`, export TRINO_HOST, run `trino-super-cli --query "SELECT 1"` — connects using the expanded value.

### Tests for User Story 2

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T007 [US2] Add table-driven tests for ${VAR} expansion in internal/configfile/configfile_test.go: test `${TRINO_HOST}` resolves to env value; test `${UNSET_VAR}` resolves to empty (treated as unset); test literal values without ${} pass through unchanged; test `${}` with empty name treated as literal
- [x] T008 [US2] Add precedence tests for env vars vs expanded config file in internal/config/config_merge_test.go: test TRINO_HOST env var overrides `host=${OTHER_VAR}` in config file; test config file `host=${TRINO_HOST}` is used when no env var and no flag

### Implementation for User Story 2

- [x] T009 [US2] Add os.ExpandEnv call to ParseFile() in internal/configfile/configfile.go: after splitting key=value and trimming, apply os.ExpandEnv to the value before the empty-value check; expansion applies to all values uniformly

**Checkpoint**: User Story 2 complete. Config file ${VAR} expansion works. Run tests with `go test ./internal/configfile/...` to verify.

---

## Phase 5: User Story 3 - Full Configuration via Environment Variables (Priority: P3)

**Goal**: All optional connection parameters (TRINO_PORT, TRINO_SSL, TRINO_INSECURE, TRINO_CATALOG, TRINO_SCHEMA, TRINO_FORMAT) work via environment variables for complete zero-flag operation.

**Independent Test**: Export all 9 TRINO_* variables and run `trino-super-cli --action list-catalogs` with zero flags — action executes with full env var configuration.

### Tests for User Story 3

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T010 [US3] Add tests for optional env vars in internal/config/config_merge_test.go: test TRINO_PORT=8443 sets Port=8443; test TRINO_SSL=true sets SSL=true; test TRINO_INSECURE=true sets Insecure=true; test TRINO_CATALOG and TRINO_SCHEMA set Catalog/Schema; test TRINO_FORMAT=table sets Format
- [x] T011 [US3] Add integration-level test in tests/integration/integration_test.go: test that full zero-flag invocation works when all TRINO_* env vars are set (mock the Trino server response)

### Implementation for User Story 3

- [x] T012 [US3] No new implementation needed — MergeFromEnv from T003 already handles all 9 TRINO_* variables. Verify all optional env var tests pass and fix any edge cases in internal/config/config.go

**Checkpoint**: User Story 3 complete. Full zero-flag operation works. Run all tests with `go test ./...` to verify.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final validation and cleanup across all user stories.

- [x] T013 Run quickstart.md validation: verify every example in specs/010-env-var-connection/quickstart.md produces the documented behavior
- [x] T014 [P] Verify all existing tests pass with `go test ./...` — no regressions from env var changes
- [x] T015 [P] Run `go vet ./...` and `gofmt -l .` — ensure code quality gates pass

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No tasks — skip
- **Phase 2 (Foundational)**: No tasks — skip
- **Phase 3 (US1)**: No dependencies — can start immediately (MVP)
- **Phase 4 (US2)**: Depends on T003 (MergeFromEnv) and T004 (main.go wiring) from Phase 3
- **Phase 5 (US3)**: Depends on T003 from Phase 3 (MergeFromEnv already handles all vars)
- **Phase 6 (Polish)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: No dependencies — start here (MVP)
- **User Story 2 (P2)**: Depends on US1 wiring (T004) being complete so ${VAR} expansion interacts correctly with precedence chain
- **User Story 3 (P3)**: Depends on US1 MergeFromEnv (T003) — but US3 is mostly additional tests since the implementation already covers all vars

### Within Each User Story

- Tests MUST be written and FAIL before implementation
- Implementation tasks follow test tasks
- Story complete before moving to next priority

### Parallel Opportunities

- T001 and T002 can run in parallel (different test files, different test concerns)
- T007 and T008 can run in parallel (different test files)
- T010 and T011 can run in parallel (different test files)
- T013, T014, T015 can all run in parallel (independent validations)

---

## Parallel Example: User Story 1

```bash
# Launch tests for User Story 1 in parallel:
Task T001: "MergeFromEnv tests in internal/config/config_merge_test.go"
Task T002: "Env var validation error tests in internal/config/config_test.go"

# After tests written and failing, implement sequentially:
Task T003: "MergeFromEnv method in internal/config/config.go"
Task T004: "Wire MergeFromEnv in main.go"
Task T005: "Update Validate() error messages in internal/config/config.go"
Task T006: "Update printHelp() in main.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Write tests T001, T002 — verify they FAIL
2. Implement T003, T004, T005, T006 — verify tests PASS
3. **STOP and VALIDATE**: `go test ./internal/config/...` passes, manual test with TRINO_* env vars works
4. Ship MVP if desired

### Incremental Delivery

1. Complete US1 → Test independently → Ship (MVP)
2. Add US2 → Test ${VAR} expansion independently → Ship
3. Add US3 → Test full zero-flag operation independently → Ship
4. Polish → Final validation

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- T003 (MergeFromEnv) handles ALL 9 env vars in one method — US3 is mostly additional test coverage
- T009 (config file expansion) is a one-line change using os.ExpandEnv
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
