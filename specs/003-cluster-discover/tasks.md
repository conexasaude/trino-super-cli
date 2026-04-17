# Tasks: Trino Cluster Discovery

**Input**: Design documents from `/specs/003-cluster-discover/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/action-contract.md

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

No setup tasks — project structure already exists from features 001 and 002.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Config changes, output formatter, and action framework are shared components needed by all user stories.

**CRITICAL**: No user story work can begin until this phase is complete.

- [x] T001 Add --action string flag and --table string flag to Config struct, with Action and Table fields, in internal/config/config.go: register via fs.StringVar in ParseFlags, add "action" and "table" to flagsSet tracking
- [x] T002 Update Validate() in internal/config/config.go: enforce mutual exclusivity (--action and --query both set returns UsageError), require at least one of --action or --query, accept "table" as valid format alongside "json", skip --query requirement when --action is provided
- [x] T003 [P] Create internal/formatter/formatter.go: implement FormatJSON(data []map[string]interface{}) string using json.MarshalIndent, and FormatTable(data []map[string]interface{}) string using text/tabwriter — extract column names from first row keys (sorted), render header row, render data rows with aligned columns
- [x] T004 [P] Create internal/action/action.go: define ActionType as string with constants (ListCatalogs, ListSchemas, ListTables, Describe, Scrape), implement ParseActionType(s string) (ActionType, error) validating against known values, implement ValidateParams(action ActionType, catalog, schema, table string) error returning descriptive errors for missing required params per action, implement GenerateSQL(action ActionType, catalog, schema, table string) (string, error) returning the SQL for list-catalogs (SHOW CATALOGS), list-schemas (SHOW SCHEMAS FROM catalog), list-tables (SELECT table_name, table_type FROM catalog.information_schema.tables WHERE table_schema = 'schema'), and describe (SHOW COLUMNS FROM catalog.schema.table)

**Checkpoint**: Config, formatter, and action framework ready — user story implementation can begin

---

## Phase 3: User Story 1 - List Cluster Metadata (Priority: P1) MVP

**Goal**: A user runs simple actions to list catalogs, schemas, and tables/views without writing SQL

**Independent Test**: Run --action list-catalogs against a test server returning catalog data, verify formatted output

### Implementation for User Story 1

- [x] T005 [US1] Implement ExecuteAction function in internal/action/action.go: takes ActionType, catalog/schema/table strings, and a *trino.Client, calls ValidateParams then GenerateSQL, then calls client.Execute(sql), returns ([]map[string]interface{}, error). Handle the list-tables case where result columns are table_name/table_type — rename to Name/Type for consistent output
- [x] T006 [US1] Update main.go run() function: after cfg.Validate(), check if cfg.Action is set — if so, parse action type, create trino client (existing pattern), call action.ExecuteAction, then route result through formatter (cfg.Format "table" → formatter.FormatTable, "json" → formatter.FormatJSON), print to stdout. If --query is set, keep existing query path but route output through formatter.FormatJSON. Update printHelp() to add Actions section documenting --action values, required flags per action, and examples for each action
- [x] T007 [P] [US1] Write unit tests for config changes in internal/config/config_test.go: TestValidate_ActionAndQueryBothSet, TestValidate_ActionWithoutQueryValid, TestValidate_NeitherActionNorQuery, TestValidate_TableFormatAccepted, TestParseFlags_ActionFlag
- [x] T008 [P] [US1] Write unit tests for formatter in internal/formatter/formatter_test.go: TestFormatTable_SingleColumn, TestFormatTable_MultipleColumns, TestFormatTable_EmptyInput, TestFormatJSON_SingleRow, TestFormatJSON_EmptyInput, TestFormatTable_ValuesAligned
- [x] T009 [P] [US1] Write unit tests for action in internal/action/action_test.go: TestGenerateSQL_ListCatalogs, TestGenerateSQL_ListSchemas, TestGenerateSQL_ListTables, TestValidateParams_ListSchemasMissingCatalog, TestValidateParams_ListTablesMissingSchema, TestParseActionType_Invalid
- [x] T010 [P] [US1] Write integration tests for list actions in tests/integration/integration_test.go: TestListCatalogs_Action (test server returns catalogs, verify stdout), TestListSchemas_Action (test server returns schemas, verify --catalog required), TestListTables_Action (test server returns tables with table_type, verify view distinction), TestActionWithConfigFile (action works with config file connection)

**Checkpoint**: At this point, User Story 1 should be fully functional — list-catalogs, list-schemas, list-tables all work with both table and JSON output

---

## Phase 4: User Story 2 - Full Cluster Scrape (Priority: P2)

**Goal**: A user runs a single scrape action to get a complete nested inventory of the entire Trino cluster including columns

**Independent Test**: Run --action scrape against a test server simulating a multi-catalog cluster, verify nested hierarchical output

### Implementation for User Story 2

- [x] T011 [US2] Create internal/action/scrape.go: define ClusterInventory struct { Catalogs []CatalogEntry, Warnings []string }, CatalogEntry { Name string, Schemas []SchemaEntry }, SchemaEntry { Name string, Tables []TableEntry }, TableEntry { Name string, Type string, Columns []ColumnEntry }, ColumnEntry { Name string, Type string }. Implement Scrape(client *trino.Client) (*ClusterInventory, error) that sequentially: (1) runs SHOW CATALOGS, (2) for each catalog runs SHOW SCHEMAS FROM catalog, (3) for each schema runs SELECT table_name, table_type FROM catalog.information_schema.tables WHERE table_schema = 'schema', (4) for each table runs SHOW COLUMNS FROM catalog.schema.table — on any query error, append to Warnings and continue to next item, return populated ClusterInventory
- [x] T012 [US2] Add FormatScrapeTable(inv *ClusterInventory) string to internal/formatter/formatter.go: render nested indented hierarchy (catalog name at margin, schemas indented 2 spaces, tables indented 4 spaces with (TYPE) suffix, columns indented 6 spaces with "name: type" format). Add FormatScrapeJSON(inv *ClusterInventory) string: json.MarshalIndent of the inventory struct
- [x] T013 [US2] Wire scrape action in main.go run(): when action is "scrape", call action.Scrape(client), then format with formatter.FormatScrapeTable or formatter.FormatScrapeJSON based on cfg.Format, print warnings to stderr
- [x] T014 [P] [US2] Write unit tests for scrape in internal/action/scrape_test.go: TestScrape_SingleCatalogMultipleSchemas (mock client returning catalogs→schemas→tables→columns), TestScrape_PermissionErrorContinues (mock client returning error for one schema, verify warnings populated and other schemas still scraped), TestScrape_EmptyCatalog (catalog with no schemas produces empty Schemas slice)
- [x] T015 [P] [US2] Write integration test for scrape in tests/integration/integration_test.go: TestScrapeAction (httptest server handling multiple sequential SQL queries returning catalogs, schemas, tables, columns — verify nested output in stdout)

**Checkpoint**: At this point, User Stories 1 AND 2 should both work — listing actions and full cluster scrape

---

## Phase 5: User Story 3 - Describe Table Structure (Priority: P3)

**Goal**: A user runs the describe action to see column names and types for a specific table or view

**Independent Test**: Run --action describe --catalog hive --schema default --table users, verify column names and types displayed

### Implementation for User Story 3

- [x] T016 [US3] Implement describe action in internal/action/action.go: GenerateSQL already handles describe from T004, ensure ExecuteAction handles describe case — SHOW COLUMNS returns Column, Type, Extra, Comment columns, map to Column and Type for clean output
- [x] T017 [US3] Update main.go printHelp() to add describe and scrape examples, update Actions section with all five action values and their required flags
- [x] T018 [P] [US3] Write unit tests for describe in internal/action/action_test.go: TestGenerateSQL_Describe, TestValidateParams_DescribeMissingTable, TestValidateParams_DescribeMissingCatalog, TestValidateParams_DescribeMissingSchema
- [x] T019 [P] [US3] Write integration test for describe in tests/integration/integration_test.go: TestDescribeAction (test server returning column data for a table, verify column names and types in output)

**Checkpoint**: All user stories should now be independently functional — listing, scrape, and describe all work

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: End-to-end validation

- [x] T020 Validate all quickstart.md scenarios work end-to-end: list-catalogs with config file, list-schemas with --catalog, list-tables with view distinction, describe with column types, scrape with nested output, JSON output for all actions, error cases (missing flags, mutual exclusivity)
- [x] T021 [P] Run full test suite (go test ./...) and verify no regressions in existing tests from features 001 and 002

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No tasks — project exists
- **Foundational (Phase 2)**: No dependencies — can start immediately
- **User Story 1 (Phase 3)**: Depends on Phase 2 (config, formatter, action framework)
- **User Story 2 (Phase 4)**: Depends on Phase 3 (action dispatch in main.go must exist)
- **User Story 3 (Phase 5)**: Depends on Phase 2 (action framework); can run in parallel with US2 for describe logic
- **Polish (Phase 6)**: Depends on all user stories being complete

### User Story Dependencies

- **US1 (P1)**: Depends on Phase 2 (config, formatter, action types) — core metadata listing
- **US2 (P2)**: Depends on US1 (needs main.go action dispatch wired up)
- **US3 (P3)**: Depends on Phase 2 (action framework) — describe is a simple single-query action

### Within Each User Story

- Config/flag changes before action implementation
- Action implementation before main.go wiring
- Unit tests can be written in parallel (different files)
- Integration tests after all implementation is complete

### Parallel Opportunities

- T003 + T004: formatter and action packages (different files, no dependencies)
- T007 + T008 + T009: all US1 test files (different packages, no dependencies)
- T010: integration tests (after T005-T006 implementation)
- T014 + T015: US2 test files (different test scopes)
- T018 + T019: US3 test files (different test scopes)
- T020 + T021: polish tasks (validation, can run together)

---

## Parallel Example: Phase 2

```bash
# T001 and T002 are sequential (same file), then T003 and T004 in parallel:
Task: "Create formatter in internal/formatter/formatter.go"
Task: "Create action framework in internal/action/action.go"
```

## Parallel Example: User Story 1

```bash
# After T005-T006 (implementation), launch all tests together:
Task: "Write config tests in internal/config/config_test.go"
Task: "Write formatter tests in internal/formatter/formatter_test.go"
Task: "Write action tests in internal/action/action_test.go"
Task: "Write integration tests in tests/integration/integration_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 2: Foundational (T001-T004) — config, formatter, action framework
2. Complete Phase 3: User Story 1 (T005-T010) — list-catalogs, list-schemas, list-tables
3. **STOP and VALIDATE**: Run list-catalogs against a real Trino cluster, verify table and JSON output
4. Can ship/use at this point

### Incremental Delivery

1. Foundation (Phase 2) → Infrastructure ready
2. Add US1 (Phase 3) → List actions work (MVP!)
3. Add US2 (Phase 4) → Full cluster scrape works
4. Add US3 (Phase 5) → Describe action works
5. Polish (Phase 6) → Full quality validation
6. Each story adds value without breaking previous stories
