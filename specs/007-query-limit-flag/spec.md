# Feature Specification: Query Limit Flag

**Feature Branch**: `007-query-limit-flag`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "add limit option (flag) to every query (only queries) we run. The default is 200."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Limit Query Results (Priority: P1)

A user runs a SQL query via the `--query` flag and wants to control how many rows are returned. By default, queries return at most 200 rows. The user can override this with a `--limit` flag to get more or fewer rows.

**Why this priority**: This is the core and only behavior — applying a row limit to user-provided queries. Without it, large queries can return unbounded results.

**Independent Test**: Can be fully tested by running `--query "SELECT * FROM large_table" --limit 10` and verifying only 10 rows are returned, or running without `--limit` and verifying 200 rows max.

**Acceptance Scenarios**:

1. **Given** a query that would return 500 rows, **When** the user runs it without `--limit`, **Then** only 200 rows are returned.
2. **Given** a query that would return 500 rows, **When** the user runs it with `--limit 50`, **Then** only 50 rows are returned.
3. **Given** a query that would return 100 rows, **When** the user runs it with `--limit 200`, **Then** all 100 rows are returned (limit does not add rows).
4. **Given** a query that already contains a LIMIT clause, **When** the user runs it with `--limit 50`, **Then** the user's LIMIT clause takes precedence (no double-limiting).

---

### Edge Cases

- What happens when `--limit` is set to 0? The query should return 0 rows.
- What happens when `--limit` is set to a very large number? The query returns all rows up to that number.
- What happens when `--query` includes its own LIMIT? The user's query should execute as-is without modification.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A `--limit` flag MUST be available to control the maximum number of rows returned by `--query` mode.
- **FR-002**: The default limit MUST be 200 when `--limit` is not provided.
- **FR-003**: The limit MUST only apply to query mode (`--query`). Actions (`--action`) MUST NOT be affected.
- **FR-004**: When a query already contains a LIMIT clause, the tool MUST NOT add an additional limit.
- **FR-005**: The limit MUST be applied by appending `LIMIT N` to the query before sending it to Trino.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Queries without `--limit` return at most 200 rows.
- **SC-002**: Queries with `--limit N` return at most N rows.
- **SC-003**: Actions are unaffected — no LIMIT is appended to action queries.
- **SC-004**: User-provided LIMIT clauses in queries are preserved (no double-limiting).

## Assumptions

- The limit is implemented by appending `LIMIT N` to the SQL query string before execution.
- A simple check for the keyword `LIMIT` (case-insensitive) in the query is sufficient to detect existing limits and avoid double-appending.
- The `--limit` flag is a positive integer. Negative values or non-integer values should produce a clear error message.
