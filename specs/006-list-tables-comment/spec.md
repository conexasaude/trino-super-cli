# Feature Specification: Comment Column Ordering

**Feature Branch**: `006-list-tables-comment`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "add comment column for views and table (list_tables) as well. The comment must be at the final (column order). Make this happen also for columns (action describe)."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - View Table/View Comments in List Tables Output (Priority: P1)

A user runs the `list-tables` action on a catalog and schema to see what tables and views exist. The output includes a Comment column alongside Name and Type, allowing the user to understand the purpose or documentation of each table and view at a glance.

**Why this priority**: This is the core behavior — adding comment visibility to the list-tables action. Users need to understand what tables/views do without having to run separate describe commands.

**Independent Test**: Can be fully tested by running `--action list-tables --catalog X --schema Y` on a schema containing tables/views with comments and verifying the Comment column appears in the output.

**Acceptance Scenarios**:

1. **Given** a schema with tables and views that have comments, **When** the user runs `--action list-tables`, **Then** the output displays Name, Type, and Comment columns for every row.
2. **Given** a schema with tables/views that have no comments, **When** the user runs `--action list-tables`, **Then** the Comment column is displayed with empty values rather than being omitted.
3. **Given** a schema where some objects have comments and others do not, **When** the user runs `--action list-tables`, **Then** the output shows the Comment column for all rows, with populated values where comments exist and empty values where they do not.

---

### Edge Cases

- What happens when a table comment is very long? The comment should be displayed as-is without truncation (the table formatter handles wrapping).
- What happens when the information schema returns a null comment? The Comment column should display an empty value.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The `list-tables` action query MUST include the table comment in its result set.
- **FR-002**: The output of `list-tables` MUST include a Comment column alongside Name and Type.
- **FR-003**: Both table and JSON output formats MUST include the Comment field for each table/view.
- **FR-004**: The Comment column MUST appear even when its value is empty or null.
- **FR-005**: The existing Name and Type columns MUST remain unchanged in content and format.
- **FR-006**: In both `list-tables` and `describe` actions, the Comment column MUST appear as the last column in the output (after Name and Type).

### Key Entities

- **Table/View Listing**: Represents a table or view within a schema. Key attributes: Name, Type (BASE TABLE vs VIEW), Comment.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users running `--action list-tables` on any schema see a Comment column in the output.
- **SC-002**: The Comment column values match exactly what the Trino information schema returns.
- **SC-003**: Existing list-tables output (Name and Type columns) remains unchanged in content and format.

## Assumptions

- The Trino information schema `tables` table includes a `table_comment` column that contains the table/view comment — this column needs to be added to the existing `SELECT` query.
- The `table_comment` column may return null for tables/views without comments, which should be displayed as an empty value.
