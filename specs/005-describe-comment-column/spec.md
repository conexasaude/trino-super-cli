# Feature Specification: Describe Comment Column

**Feature Branch**: `005-describe-comment-column`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "In the column list - for action describe - We must see a comment column"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - View Column Comments in Describe Output (Priority: P1)

A user runs the `describe` action on a table to inspect its schema. The output includes a Comment column alongside the column Name and Type, allowing the user to understand the purpose or documentation of each column at a glance.

**Why this priority**: This is the core and only behavior — displaying the comment column in describe output. Without it, users lose access to column-level documentation that exists in the Trino cluster.

**Independent Test**: Can be fully tested by running `--action describe --catalog X --schema Y --table Z` on a table with commented columns and verifying the Comment column appears in the output.

**Acceptance Scenarios**:

1. **Given** a table with columns that have comments, **When** the user runs `--action describe`, **Then** the output displays Name, Type, and Comment columns for every row.
2. **Given** a table with columns that have no comments, **When** the user runs `--action describe`, **Then** the Comment column is displayed with empty/null values rather than being omitted.
3. **Given** a table where some columns have comments and others do not, **When** the user runs `--action describe`, **Then** the output shows the Comment column for all rows, with populated values where comments exist and empty values where they do not.

---

### Edge Cases

- What happens when the Trino cluster returns no Comment field at all in the column metadata? The output should still render a Comment column with empty values.
- What happens when a column comment is very long? The comment should be displayed as-is without truncation (the table formatter handles wrapping).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The `describe` action MUST include the Comment column in its output alongside Name and Type.
- **FR-002**: The Comment column MUST NOT be removed or filtered out during result normalization.
- **FR-003**: Both table and JSON output formats MUST include the Comment field for each column.
- **FR-004**: The Comment column MUST appear even when its value is empty or null.

### Key Entities

- **Column Description**: Represents a table column's metadata as returned by Trino's `SHOW COLUMNS` statement. Key attributes: Column Name, Type, Comment.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users running `--action describe` on any table see a Comment column in the output.
- **SC-002**: The Comment column values match exactly what Trino returns from `SHOW COLUMNS`.
- **SC-003**: Existing describe output (Name and Type columns) remains unchanged in content and format.

## Assumptions

- The Trino `SHOW COLUMNS FROM catalog.schema.table` statement already returns a Comment field in its response — no query changes are needed, only the normalization step that currently drops it.
- The Extra column should continue to be excluded from output as it was before this change (only Comment is being restored).
