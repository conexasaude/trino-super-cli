# Tasks: Trino Query AI Agent Skill

**Input**: Design documents from `/specs/008-trino-query-skill/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/skill-contract.md

**Tests**: Not applicable — this is a documentation/configuration artifact (single SKILL.md file). No code changes to the binary.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Skill file**: `skills/trino-query/SKILL.md` (repository root, per clarification)
- **Binary**: `bin/trino-super-cli` (built via `make build`)
- **Config**: `~/.config/trino-super-cli/config.properties`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create skill directory and initial SKILL.md with frontmatter and skeleton structure

- [x] T001 Create skill directory `skills/trino-query/` at repository root
- [x] T002 Create `skills/trino-query/SKILL.md` with YAML frontmatter (name: `trino-query`, description, metadata) and top-level section skeleton: Prerequisites, Usage, Flag Reference, Error Handling, Examples

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Write the installation/prerequisites section that all user stories depend on

**CRITICAL**: No user story work can begin until this phase is complete

- [x] T003 Write the Prerequisites section in `skills/trino-query/SKILL.md` covering: how to build the binary (`make build`), binary location (`bin/trino-super-cli` or on PATH via `make install`), and config file setup (`~/.config/trino-super-cli/config.properties`)

**Checkpoint**: Foundation ready — skill file exists with prerequisites, user story content can now be written

---

## Phase 3: User Story 1 - Query Trino via AI Agent (Priority: P1) MVP

**Goal**: Enable AI agents to execute SQL queries against a Trino cluster and receive structured JSON results

**Independent Test**: Invoke the skill with a simple query (`SELECT 1`) via an AI agent and verify structured JSON results are returned

### Implementation for User Story 1

- [x] T004 [US1] Write the Query Mode section in `skills/trino-query/SKILL.md` explaining how to use `--query` flag, `--format json` default, `--limit` row control, and stdin pipe support
- [x] T005 [US1] Write the Query Result Format subsection in `skills/trino-query/SKILL.md` documenting the JSON array output structure with examples
- [x] T006 [US1] Write the Error Handling section in `skills/trino-query/SKILL.md` documenting all error categories (connection, auth, query syntax, unsupported statement) with exit codes (0/1/2) and stderr output format

**Checkpoint**: At this point, an AI agent reading the skill can successfully execute SQL queries against a Trino cluster

---

## Phase 4: User Story 2 - Discover Cluster Metadata via AI Agent (Priority: P2)

**Goal**: Enable AI agents to discover catalogs, schemas, tables, and columns in a Trino cluster via action mode

**Independent Test**: Invoke the skill with `--action list-catalogs` via an AI agent and verify structured catalog listing is returned

### Implementation for User Story 2

- [x] T007 [US2] Write the Action Mode section in `skills/trino-query/SKILL.md` documenting all five actions (list-catalogs, list-schemas, list-tables, describe, scrape) with their required flags and output descriptions
- [x] T008 [US2] Write the Action Results subsection in `skills/trino-query/SKILL.md` documenting output format per action (normalized column names: Name, Type, Comment) and `--format table` vs `--format json` options
- [x] T009 [US2] Add action-specific validation rules to the Error Handling section in `skills/trino-query/SKILL.md` (e.g., list-tables requires --catalog and --schema, describe requires --table)

**Checkpoint**: At this point, an AI agent can both query data AND discover cluster metadata

---

## Phase 5: User Story 3 - Configure Connection Parameters (Priority: P3)

**Goal**: Enable agents to connect to any Trino environment with full connection parameter support

**Independent Test**: Connect to a cluster with custom host, port, SSL, and auth settings, then run a query

### Implementation for User Story 3

- [x] T010 [US3] Write the Complete Flag Reference section in `skills/trino-query/SKILL.md` with all flags organized by category: Required (host, user, password), Query (--query, --limit, --format), Action (--action, --catalog, --schema, --table), Optional (--port, --ssl, --insecure, --config)
- [x] T011 [US3] Write the Config File subsection in `skills/trino-query/SKILL.md` documenting the config.properties format, supported keys, default path, and flag precedence rules (CLI flags > config file > defaults)
- [x] T012 [US3] Write the Examples section in `skills/trino-query/SKILL.md` with complete invocations covering: basic query, query with limit, list-catalogs, list-tables in a schema, describe a table, scrape full inventory, SSL connection, custom port, config file usage

**Checkpoint**: All user stories complete — the skill is fully documented

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final review, validation, and project-level integration

- [x] T013 Review complete `skills/trino-query/SKILL.md` for consistency, accuracy against binary behavior (verify all flags match main.go help output), and self-containedness (SC-004: agent can use it without external docs)
- [x] T014 Verify the skill is discoverable by testing that `skills/trino-query/SKILL.md` exists and the frontmatter is valid YAML with correct name and description fields

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Stories (Phase 3-5)**: All depend on Foundational phase completion
  - US1 (Phase 3) must complete first since US2 and US3 extend the same file
  - US2 (Phase 4) can start after US1
  - US3 (Phase 5) can start after US2
- **Polish (Phase 6)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational — No dependencies on other stories
- **User Story 2 (P2)**: Can start after US1 — Extends the same SKILL.md file
- **User Story 3 (P3)**: Can start after US2 — Extends the same SKILL.md file

### Parallel Opportunities

Since this is a single-file feature, parallelism is limited to within-phase tasks that target different sections:
- T004, T005, T006 (US1) can be written as separate sections and merged
- T007, T008, T009 (US2) target distinct subsections
- T010, T011, T012 (US3) target distinct sections

---

## Parallel Example: User Story 1

```text
# These target different sections of the same file and can be drafted in parallel:
Task: "Write the Query Mode section"
Task: "Write the Query Result Format subsection"
Task: "Write the Error Handling section"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Create skill directory and skeleton
2. Complete Phase 2: Write prerequisites section
3. Complete Phase 3: Write query mode documentation
4. **STOP and VALIDATE**: Test that an agent can use the skill to execute a query
5. The skill is already useful at this point

### Incremental Delivery

1. Complete Setup + Foundational → Skill file with prerequisites
2. Add User Story 1 → Test query mode → Skill is minimally useful (MVP!)
3. Add User Story 2 → Test action mode → Skill supports metadata discovery
4. Add User Story 3 → Test all flags → Skill is complete with full flag reference
5. Polish → Final review and validation

---

## Notes

- Single-file feature: all tasks modify `skills/trino-query/SKILL.md`
- No code changes to the Go binary — purely a documentation artifact
- The skill wraps an existing binary; accuracy of flag documentation is critical
- Each section should be self-contained so an agent can skip to what it needs
- Verify against `main.go` help output (printHelp function) for flag accuracy
