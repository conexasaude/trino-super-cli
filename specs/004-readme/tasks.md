# Tasks: Project README

**Input**: Design documents from `/specs/004-readme/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, quickstart.md
**Tests**: Not requested — documentation feature. Validation is visual (GitHub render check).

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- Project root: `trino-super-cli/`
- README target: `README.md` at repository root
- Source: `main.go`, `internal/` packages (reference only, not modified)

---

## Phase 1: Setup

**Purpose**: No project setup needed — documentation feature extending existing project.

No setup tasks — project structure already exists.

---

## Phase 2: Foundational (No prerequisites needed)

**Purpose**: No shared infrastructure — single README file is the sole deliverable.

No foundational tasks — jump directly to user stories.

---

## Phase 3: User Story 1 - Quick Start Guide (Priority: P1) MVP

**Goal**: A new user reads the README and can understand what the tool does, install it, and run their first command.

**Independent Test**: A developer unfamiliar with the project reads the README and successfully builds and runs the tool.

### Implementation for User Story 1

- [x] T001 [US1] Create README.md at repository root with title "trino-super-cli", one-sentence description ("A CLI tool for querying and exploring Trino clusters"), and section structure: Installation, Quick Start, Usage, Actions, Configuration, Output Formats, Project Structure, Development
- [x] T002 [US1] Write Installation section in README.md: show `go build -o trino-super-cli .` command, note Go 1.22+ requirement, show `--version` flag for verification
- [x] T003 [US1] Write Quick Start section in README.md: show example connecting to a Trino cluster with `--host`, `--user`, `--password` flags, demonstrate both a query (`--query "SELECT 1"`) and an action (`--action list-catalogs`), show table and JSON output examples

**Checkpoint**: At this point, US1 is complete — users can discover, install, and run the tool from the README alone.

---

## Phase 4: User Story 2 - Reference Documentation (Priority: P2)

**Goal**: A user who has installed the tool can look up any flag, action, or config option from the README.

**Independent Test**: An experienced user finds the correct command for a specific task (e.g., "list tables in hive.default") by searching the README.

### Implementation for User Story 2

- [x] T004 [US2] Write Usage section in README.md: document all CLI flags organized by category — Required Flags (--host, --user, --password), Query Flags (--query), Action Flags (--action, --catalog, --schema, --table), Optional Flags (--port, --ssl, --insecure, --format), Meta Flags (--help, --version). Format as a table with Flag, Description, Default columns
- [x] T005 [US2] Write Actions section in README.md: document all five actions (list-catalogs, list-schemas, list-tables, describe, scrape) with required flags per action and an example command for each. Show table output example for list-catalogs and JSON output example for list-schemas
- [x] T006 [US2] Write Configuration section in README.md: document config file format (key=value properties, # comments, blank lines), default path (~/.config/trino-super-cli/config.properties), all supported keys (host, port, ssl, insecure, catalog, schema, user, password, format), precedence rules (CLI flags > config file > defaults), and a complete config file example
- [x] T007 [US2] Write Output Formats section in README.md: document table format (default for actions, aligned columns) and JSON format (default for --query, machine-readable), show how to switch with --format flag, include brief example of each format

**Checkpoint**: At this point, US1 and US2 are complete — the README covers all user-facing functionality.

---

## Phase 5: User Story 3 - Project Overview for Contributors (Priority: P3)

**Goal**: A potential contributor understands the project structure and can run the test suite.

**Independent Test**: A new contributor clones the repo, reads the Development section, and runs the tests.

### Implementation for User Story 3

- [x] T008 [US3] Write Project Structure section in README.md: show directory tree with main.go, internal/ subpackages (action, config, configfile, formatter, trino, version), and tests/integration/. Briefly describe each package's responsibility
- [x] T009 [US3] Write Development section in README.md: show `go test ./... -count=1` command for running the test suite, mention integration tests in tests/integration/, note zero external dependencies (Go standard library only)

**Checkpoint**: All user stories complete — the README covers quick start, reference, and contributor onboarding.

---

## Phase 6: Polish & Validation

**Purpose**: Final quality check.

- [x] T010 Verify README.md renders correctly as valid Markdown: check heading hierarchy, code blocks have language tags, tables are well-formed, all flag names match --help output from main.go
- [x] T011 [P] Verify all example commands in README.md are accurate: cross-reference flag names and action values against printHelp() in main.go, confirm config file keys match internal/configfile/ implementation

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No tasks
- **Foundational (Phase 2)**: No tasks
- **User Story 1 (Phase 3)**: No dependencies — can start immediately
- **User Story 2 (Phase 4)**: Depends on Phase 3 (same file, sections build on each other)
- **User Story 3 (Phase 5)**: Depends on Phase 4 (same file, appending sections)
- **Polish (Phase 6)**: Depends on all user stories being complete

### User Story Dependencies

- **US1 (P1)**: No dependencies — core quick start content
- **US2 (P2)**: Depends on US1 (same file, adds reference sections)
- **US3 (P3)**: Depends on US2 (same file, adds contributor sections)

### Parallel Opportunities

- T001-T003 are sequential (same file, each adds content)
- T004-T007 are sequential (same file, each adds a section)
- T008-T009 are sequential (same file)
- T010 + T011: can run in parallel (validation only, different verification angles)

---

## Parallel Example: Polish Phase

```bash
# T010 and T011 can run together:
Task: "Verify Markdown rendering"
Task: "Verify command accuracy"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 3: User Story 1 (T001-T003) — title, install, quick start
2. **STOP and VALIDATE**: Read the README, verify it renders on GitHub, try the install steps
3. Can ship/use at this point — basic README exists

### Incremental Delivery

1. US1 (Phase 3) → Quick start works (MVP!)
2. US2 (Phase 4) → Full reference documentation
3. US3 (Phase 5) → Contributor documentation
4. Polish (Phase 6) → Final validation
5. Each story adds value without breaking previous stories
