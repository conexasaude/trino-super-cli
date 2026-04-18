# Tasks: Cross-Platform Binaries

**Input**: Design documents from `/specs/009-cross-platform-binaries/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/build-contract.md

**Tests**: Not explicitly requested. Existing `go test ./...` validates binary correctness.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Makefile**: `Makefile` (repository root)
- **Binary output**: `bin/` directory
- **Source code**: `main.go`, `internal/` (no changes needed)

---

## Phase 1: Setup

**Purpose**: Define the build variables and platform targets needed by all user stories

- [x] T001 Add platform target variables to `Makefile`: define `BINARY_NAME_LINUX` and `BINARY_NAME_WINDOWS` with naming pattern `trino-super-cli-linux-amd64` and `trino-super-cli-windows-amd64.exe`

---

## Phase 2: Foundational

**Purpose**: Ensure the existing `build` target remains unchanged and the `bin/` directory is auto-created

- [x] T002 Verify the existing `build` target in `Makefile` still uses `$(BUILD_DIR)/$(BINARY_NAME)` output path and `mkdir -p` is present for `$(BUILD_DIR)`

**Checkpoint**: Existing build behavior confirmed intact

---

## Phase 3: User Story 1 - Build Binaries for Multiple OS (Priority: P1) MVP

**Goal**: Add cross-compilation targets that produce Linux and Windows binaries in `bin/`

**Independent Test**: Run `make build-all` and verify both `bin/trino-super-cli-linux-amd64` and `bin/trino-super-cli-windows-amd64.exe` are produced

### Implementation for User Story 1

- [x] T003 [US1] Add `build-linux` target to `Makefile` that cross-compiles with `GOOS=linux GOARCH=amd64` and outputs to `$(BUILD_DIR)/$(BINARY_NAME_LINUX)` using the existing `$(LDFLAGS)`
- [x] T004 [US1] Add `build-windows` target to `Makefile` that cross-compiles with `GOOS=windows GOARCH=amd64` and outputs to `$(BUILD_DIR)/$(BINARY_NAME_WINDOWS)` using the existing `$(LDFLAGS)`
- [x] T005 [US1] Add `build-all` target to `Makefile` that depends on `build-linux` and `build-windows`
- [x] T006 [US1] Update `.PHONY` declaration in `Makefile` to include `build-linux`, `build-windows`, and `build-all`

**Checkpoint**: `make build-all` produces both platform binaries

---

## Phase 4: User Story 2 - Single Platform Build Preserved (Priority: P2)

**Goal**: Verify the existing `make build` workflow is completely unchanged

**Independent Test**: Run `make build` and confirm it produces `bin/trino-super-cli` identical to before

### Implementation for User Story 2

- [x] T007 [US2] Verify `make build` still produces `bin/trino-super-cli` without any platform suffix, and that the output is identical to the pre-change binary (same flags, same behavior)
- [x] T008 [US2] Verify `make clean && make build` and `make build-all` can run independently without interfering with each other

**Checkpoint**: Default build is completely unchanged

---

## Phase 5: User Story 3 - CI-Ready Distribution (Priority: P3)

**Goal**: Ensure all binaries have version metadata and the `ci` target is updated

**Independent Test**: Run `make build-all` and verify each binary shows correct version info with `--version`

### Implementation for User Story 3

- [x] T009 [US3] Verify version metadata is embedded in all cross-compiled binaries by running `--version` on each and checking version, commit, and build date are displayed
- [x] T010 [US3] Update the `ci` target in `Makefile` to use `build-all` instead of `build` so CI produces all platform binaries

**Checkpoint**: All binaries contain version info, CI target produces all platforms

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Update skill documentation and verify end-to-end

- [x] T011 Update `skills/trino-query/SKILL.md` Prerequisites section to document the new `make build-all` target and cross-platform binary names in `bin/`
- [x] T012 Run `make clean && make build-all && make test` to verify the full pipeline works end-to-end: clean state, all platforms built, all tests pass

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Phase 1
- **User Story 1 (Phase 3)**: Depends on Phase 2 — core cross-compilation targets
- **User Story 2 (Phase 4)**: Depends on Phase 3 — verifies US1 didn't break existing build
- **User Story 3 (Phase 5)**: Depends on Phase 3 — verifies version embedding and updates CI
- **Polish (Phase 6)**: Depends on all user stories

### User Story Dependencies

- **US1 (P1)**: Core implementation — no story dependencies
- **US2 (P2)**: Validation of US1 — verifies US1 didn't break existing build
- **US3 (P3)**: Extends US1 — verifies version metadata and updates CI target

### Parallel Opportunities

- T003 and T004 target separate Makefile entries and can be written together
- T007 and T008 are verification tasks that can run in parallel
- T009 and T010 are independent verification + update tasks

---

## Parallel Example: User Story 1

```text
# These add separate Makefile targets and can be written in parallel:
Task: "Add build-linux target to Makefile"
Task: "Add build-windows target to Makefile"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Add platform variables
2. Complete Phase 2: Verify existing build intact
3. Complete Phase 3: Add cross-compilation targets
4. **STOP and VALIDATE**: Run `make build-all` and verify both binaries exist
5. The feature is already useful — developers can build for both platforms

### Incremental Delivery

1. Setup + Foundational → Variables defined, existing build verified
2. Add US1 → Cross-compilation targets work → MVP!
3. Add US2 → Default build verified unchanged
4. Add US3 → CI target updated, version info confirmed
5. Polish → Skill docs updated, full pipeline verified

---

## Notes

- Single file change: `Makefile` (plus minor update to `skills/trino-query/SKILL.md`)
- No Go source code changes required
- Uses Go's built-in cross-compilation (GOOS/GOARCH)
- Existing `go test ./...` validates binary correctness — no new test files needed
- The `.gitignore` already ignores `bin/` so cross-compiled binaries won't be committed
