# Feature Specification: Trino Cluster Discovery

**Feature Branch**: `003-cluster-discover`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "develop actions to scrape the trino cluster, the catalogs, schemas, tables and views easily"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - List Cluster Metadata (Priority: P1) MVP

A user wants to quickly see what data sources are available in their Trino cluster without writing SQL queries. They run a simple action command and get a clean, readable list of catalogs, schemas, or tables.

**Why this priority**: This is the most fundamental discovery need — users must first know what exists before they can query it. It replaces manual `SHOW CATALOGS`, `SHOW SCHEMAS`, and `SHOW TABLES` SQL with convenient one-liner actions.

**Independent Test**: Can be fully tested by connecting to a Trino cluster and running each action (`list-catalogs`, `list-schemas`, `list-tables`) individually, verifying the output matches the corresponding SQL query results.

**Acceptance Scenarios**:

1. **Given** a connected Trino cluster with multiple catalogs, **When** the user runs the list-catalogs action, **Then** all available catalogs are displayed in a clean list
2. **Given** a catalog with multiple schemas, **When** the user runs the list-schemas action specifying a catalog, **Then** all schemas within that catalog are displayed
3. **Given** a schema with tables and views, **When** the user runs the list-tables action specifying a catalog and schema, **Then** all tables and views are displayed with an indicator distinguishing views from tables
4. **Given** a user with a config file containing connection details, **When** the user runs any action with only the action flag and catalog/schema parameters, **Then** the action succeeds using config file connection settings
5. **Given** an action is specified without --query, **When** the user runs the command, **Then** --query is not required (the action generates the appropriate SQL internally)

---

### User Story 2 - Full Cluster Scrape (Priority: P2)

A user wants a complete inventory of everything in their Trino cluster — all catalogs, their schemas, and all tables/views within each schema — in a single command. This is useful for documentation, auditing, or understanding the full data landscape.

**Why this priority**: After individual listing works, the scrape action provides a powerful "give me everything" capability. It's the key differentiator from just running SQL manually.

**Independent Test**: Can be tested by running the scrape action against a cluster with at least 2 catalogs, each containing multiple schemas and tables, then verifying the output contains the complete hierarchy.

**Acceptance Scenarios**:

1. **Given** a Trino cluster with multiple catalogs, schemas, and tables, **When** the user runs the scrape action, **Then** a complete nested hierarchical inventory is produced showing catalogs containing schemas, schemas containing tables/views, and tables containing their columns
2. **Given** a scrape is running on a large cluster, **When** a particular schema or table cannot be accessed due to permissions, **Then** the scrape continues and reports the inaccessible items with a warning rather than failing entirely
3. **Given** the scrape output, **When** a user reviews it, **Then** the output clearly distinguishes tables from views

---

### User Story 3 - Describe Table Structure (Priority: P3)

A user wants to see the column structure (names, types) of a specific table or view to understand what data it contains before querying it.

**Why this priority**: This is a natural drill-down step after discovering tables — users need to know column names and types to write meaningful queries.

**Independent Test**: Can be tested by specifying a known table and verifying the output contains all column names and data types.

**Acceptance Scenarios**:

1. **Given** a specific table in a known catalog and schema, **When** the user runs the describe action specifying the full table path, **Then** all column names and data types are displayed
2. **Given** a view in a known catalog and schema, **When** the user runs the describe action, **Then** the view's column names and types are displayed

---

### Edge Cases

- What happens when a user runs `list-schemas` without specifying a catalog? The tool must report a clear error indicating that --catalog is required for this action.
- What happens when a user runs `list-tables` without specifying --schema? The tool must report a clear error indicating that both --catalog and --schema are required for this action.
- What happens when the specified catalog or schema does not exist? The tool must report a clear error indicating the object was not found.
- What happens when a user provides both --action and --query? The tool must report an error since these are mutually exclusive modes.
- What happens when a scrape encounters a permission error on one catalog? The scrape continues to other catalogs and reports the error for the inaccessible one.

## Clarifications

### Session 2026-04-17

- Q: What output format should actions use? → A: Both JSON and human-readable table formats, controlled by --format flag. Default is table for actions, json for --query.
- Q: Should scrape include column details for each table/view? → A: Yes, include column names and types for every table and view in the scrape output.
- Q: How should scrape output be structured? → A: Nested hierarchy — catalogs contain schemas, schemas contain tables/views, tables have columns.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The tool MUST support an `--action` flag that accepts: `list-catalogs`, `list-schemas`, `list-tables`, `describe`, `scrape`
- **FR-002**: When `--action list-catalogs` is specified, the tool MUST display all available catalogs on the connected Trino cluster
- **FR-003**: When `--action list-schemas` is specified, the tool MUST require a `--catalog` parameter and display all schemas within that catalog
- **FR-004**: When `--action list-tables` is specified, the tool MUST require both `--catalog` and `--schema` parameters and display all tables and views, distinguishing between the two
- **FR-005**: When `--action describe` is specified, the tool MUST require `--catalog`, `--schema`, and a `--table` parameter and display column names and data types
- **FR-006**: When `--action scrape` is specified, the tool MUST traverse the entire cluster (all catalogs → all schemas → all tables/views → columns) and produce a complete hierarchical inventory including column names and types for each table and view
- **FR-007**: The `--action` flag and `--query` flag MUST be mutually exclusive — specifying both must produce a clear error
- **FR-008**: When `--action` is specified, the `--query` flag MUST NOT be required — the tool generates the appropriate SQL internally based on the action
- **FR-009**: The tool MUST support both human-readable table format and JSON format for action output, controlled by the existing --format flag. Actions default to table format; --query mode defaults to JSON format
- **FR-010**: Connection settings (host, port, user, password, ssl, insecure) MUST work identically for actions as they do for queries, including config file support
- **FR-011**: The scrape action MUST continue processing when encountering permission errors or missing objects, reporting warnings for failures rather than stopping entirely

### Key Entities

- **Catalog**: A top-level data source in Trino (e.g., "hive", "postgresql", "iceberg"). Identified by name.
- **Schema**: A namespace within a catalog containing tables and views. Identified by catalog + schema name.
- **Table**: A structured data object within a schema. Identified by catalog + schema + table name. Has columns.
- **View**: A virtual table defined by a query, stored within a schema. Identified like a table but distinguishable from tables.
- **Column**: An attribute of a table or view, with a name and data type.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A user can list all catalogs in a cluster with a single command (no SQL knowledge required)
- **SC-002**: A user can navigate from catalog → schema → tables in under 3 commands
- **SC-003**: The scrape action produces a complete nested inventory (catalogs → schemas → tables/views → columns) of a cluster with 50+ tables in under 60 seconds
- **SC-004**: Every action produces clear, human-readable output that requires no post-processing to understand
- **SC-005**: Error messages clearly indicate what parameter is missing or invalid, guiding the user to the correct usage

## Assumptions

- The existing `--query` mode for raw SQL execution remains unchanged and fully functional
- Actions use Trino's standard SQL (`SHOW CATALOGS`, `SHOW SCHEMAS`, `SHOW TABLES`, `SHOW COLUMNS`) internally
- Views are distinguishable from tables through Trino's `SHOW TABLES` output or information schema queries
- Users already have valid Trino credentials (the tool does not manage authentication)
- The tool connects to a single Trino cluster per invocation (no multi-cluster discovery)
- Config file support (from feature 002) applies to all actions — users can store connection settings and run actions with minimal flags
- The `--table` flag is a new flag specific to the describe action and is not used by the query mode
