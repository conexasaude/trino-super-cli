# Tasks: Binary Install Skill

**Input**: Design documents from `/specs/012-install-binary-skill/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Not requested — feature is a documentation/configuration artifact (SKILL.md files). Verification is manual (invoke skills in Claude Code).

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Skills**: `skills/` at repository root (project skills, distinct from `.claude/skills/`)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create the skill directory structure needed by all user stories

- [x] T001 Create `skills/install-binary/` directory for the new skill artifact

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: No foundational tasks needed — the existing `Makefile` with `build`, `install`, and cross-platform targets serves as the shared infrastructure. All user stories can begin immediately.

**Checkpoint**: Foundation ready — user story implementation can begin in parallel

---

## Phase 3: User Story 1 - Automatic Binary Installation via Skill (Priority: P1) 🎯 MVP

**Goal**: When a user invokes the trino-query skill, the skill automatically detects if the binary is missing and builds it before executing the query — zero manual setup required.

**Independent Test**: Remove the binary (`rm -f ./bin/trino-super-cli`), invoke the trino-query skill with any query, and verify the binary is automatically built and the query executes successfully.

### Implementation for User Story 1

- [x] T002 [US1] Add a "Binary Setup" section at the top of `skills/trino-query/SKILL.md` (after the Prerequisites section) with instructions for Claude to: (1) check if `./bin/trino-super-cli` exists, (2) check if `trino-super-cli` is on PATH via `which`, (3) if neither found, run `make build`, (4) if build fails, report error and stop, (5) proceed with the resolved binary path
- [x] T003 [US1] Update the existing "Prerequisites" section in `skills/trino-query/SKILL.md` to reflect that binary setup is now automatic — simplify the "Build from source" and "Or install to PATH" subsections into a brief note pointing to the new auto-setup behavior
- [x] T004 [US1] Verify the modified trino-query skill by removing `./bin/trino-super-cli` (if it exists), invoking `/trino-query` with a simple query, and confirming the binary is auto-built and the query executes

**Checkpoint**: At this point, User Story 1 should be fully functional — the trino-query skill auto-builds the binary when missing.

---

## Phase 4: User Story 2 - Explicit Binary Installation via Dedicated Skill (Priority: P2)

**Goal**: A user can explicitly invoke the `install-binary` skill to build the binary locally or install it globally, with clear error handling for missing prerequisites.

**Independent Test**: Invoke `/install-binary` and verify the binary appears at `./bin/trino-super-cli` with correct version info. Then invoke `/install-binary --global` and verify it installs to `/usr/local/bin/`.

### Implementation for User Story 2

- [x] T005 [P] [US2] Create `skills/install-binary/SKILL.md` with YAML frontmatter (name: `install-binary`, description, user-invocable: true) and skill body covering: Go prerequisite check (`go version`), local build (`make build`), global install (`make install`), error handling for missing Go and permission failures, and binary verification (`./bin/trino-super-cli --version`)
- [x] T006 [US2] Verify the install-binary skill by removing `./bin/trino-super-cli`, invoking `/install-binary`, and confirming the binary is built with correct version output

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently.

---

## Phase 5: User Story 3 - Cross-Platform Build Support (Priority: P3)

**Goal**: The install-binary skill supports cross-platform build instructions for Linux amd64 and Windows amd64, in addition to the default current-platform build.

**Independent Test**: Invoke `/install-binary --platform linux` and verify `./bin/trino-super-cli-linux-amd64` is produced. Invoke `/install-binary --platform all` and verify both platform variants are built.

### Implementation for User Story 3

- [x] T007 [US3] Add a "Cross-Platform Builds" section to `skills/install-binary/SKILL.md` documenting `--platform linux` (runs `make build-linux`), `--platform windows` (runs `make build-windows`), and `--platform all` (runs `make build-all`), including expected output file names for each variant
- [x] T008 [US3] Verify cross-platform support by invoking `/install-binary --platform linux` and confirming `./bin/trino-super-cli-linux-amd64` is created

**Checkpoint**: All user stories should now be independently functional.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final validation and cleanup across all user stories

- [x] T009 Run quickstart.md validation: execute each quickstart scenario and confirm expected behavior
- [x] T010 [P] Verify both skills work together: remove binary, invoke trino-query (auto-builds), then invoke install-binary --global (installs globally), then invoke trino-query again (uses global binary)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: No tasks — skipped
- **User Stories (Phase 3-5)**: All depend on Setup (Phase 1) completion
  - US1 (Phase 3) and US2 (Phase 4) can proceed in parallel (different files)
  - US3 (Phase 5) depends on US2 completion (modifies the same file)
- **Polish (Phase 6)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Modifies `skills/trino-query/SKILL.md` — independent of US2/US3
- **User Story 2 (P2)**: Creates `skills/install-binary/SKILL.md` — independent of US1
- **User Story 3 (P3)**: Extends `skills/install-binary/SKILL.md` — depends on US2

### Parallel Opportunities

- T002 (US1, trino-query modification) and T005 (US2, install-binary creation) can run in parallel — they modify different files
- T004 and T006 (verification tasks) can run in parallel after their respective implementation tasks

---

## Parallel Example: User Stories 1 & 2

```bash
# Launch US1 and US2 implementation together (different files):
Task: "T002 [US1] Add Binary Setup section to skills/trino-query/SKILL.md"
Task: "T005 [US2] Create skills/install-binary/SKILL.md"

# After both complete, verify in parallel:
Task: "T004 [US1] Verify trino-query auto-build behavior"
Task: "T006 [US2] Verify install-binary skill"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (create directory)
2. Complete Phase 3: User Story 1 (modify trino-query)
3. **STOP and VALIDATE**: Remove binary, invoke trino-query, confirm auto-build
4. Ship — users now get zero-setup experience

### Incremental Delivery

1. Setup + US1 → Auto-build in trino-query (MVP!)
2. Add US2 → Dedicated install-binary skill
3. Add US3 → Cross-platform build support
4. Polish → Full quickstart validation

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- No Go code changes — all tasks are SKILL.md documentation artifacts
