# Feature Specification: Fix Security Vulnerabilities & Bugs

**Feature Branch**: `011-fix-security-vulns`
**Created**: 2026-04-18
**Status**: Draft
**Input**: User description: "read the vulnerabilities explained and fix all of them"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - SQL Injection Protection (Priority: P1)

A user provides catalog, schema, or table names via CLI flags or those names are read from Trino query results. Today these values are interpolated directly into SQL queries without quoting, allowing SQL injection. After this fix, all identifier values are properly quoted with double-quote escaping so that no injected SQL can alter the query structure.

**Why this priority**: SQL injection is a critical security vulnerability. Even though catalog/schema/table names originate from the Trino cluster itself or CLI flags, a crafted name could alter query semantics. This is the highest-severity issue.

**Independent Test**: Can be fully tested by creating a Trino catalog/schema/table with special characters (e.g., spaces, quotes, semicolons) and verifying that `list-schemas`, `list-tables`, `describe`, and `scrape` actions all handle them correctly without error. Also test that a CLI-provided `--catalog` value with SQL metacharacters is safely quoted.

**Acceptance Scenarios**:

1. **Given** a catalog named `my; DROP TABLE x;--`, **When** the user runs `--action list-schemas --catalog "my; DROP TABLE x;--"`, **Then** the query is sent with the identifier properly double-quoted and Trino treats it as a literal identifier, not SQL syntax.
2. **Given** a schema named `public data` (contains space), **When** the user runs `--action list-tables --catalog hive --schema "public data"`, **Then** the schema name is quoted and the query succeeds.
3. **Given** a catalog named `test"cat`, **When** the user runs `--action list-schemas --catalog 'test"cat'`, **Then** the embedded double quote is escaped as `""` inside the quoted identifier.

---

### User Story 2 - HTTP Client Timeout (Priority: P1)

A user runs a query against a Trino server that is slow or unresponsive. Today the CLI hangs indefinitely with no feedback. After this fix, the HTTP client has a configurable timeout so the user receives a clear connection timeout error instead of hanging.

**Why this priority**: A hung CLI with no feedback is a bad user experience and can appear as a tool malfunction. This is a high-severity reliability issue.

**Independent Test**: Can be fully tested by pointing the CLI at a non-responsive port and verifying it times out within the expected duration with a clear error message.

**Acceptance Scenarios**:

1. **Given** a Trino server that does not respond within the timeout period, **When** the user runs any query or action, **Then** the CLI reports a timeout error within the configured duration and exits with code 1.
2. **Given** the default configuration, **When** the user runs a normal query against a healthy server, **Then** the query completes successfully within the timeout.

---

### User Story 3 - Plaintext Credential Warning (Priority: P2)

A user runs the CLI with `--password` but without `--ssl`. The credentials are sent as base64 over plain HTTP with no warning. After this fix, the CLI warns the user when credentials are being sent over an unencrypted connection.

**Why this priority**: Protecting user credentials in transit is important, but this is a warning rather than a blocking behavior since some internal networks may not require TLS.

**Independent Test**: Can be fully tested by running any command with `--password` and without `--ssl` and verifying a warning is printed to stderr.

**Acceptance Scenarios**:

1. **Given** a user provides `--password secret` without `--ssl`, **When** the CLI starts, **Then** a warning is printed to stderr about credentials being sent over an unencrypted connection.
2. **Given** a user provides `--password secret` with `--ssl`, **When** the CLI starts, **Then** no such warning is printed.

---

### User Story 4 - Restricted Environment Variable Expansion (Priority: P2)

A user has a config file that uses `${ENV_VAR}` syntax for variable expansion. Today, any environment variable on the system can be referenced, which means a malicious config file could exfiltrate sensitive environment variables through error messages. After this fix, only `TRINO_*` prefixed environment variables are expanded, and references to other variables produce a warning.

**Why this priority**: Preventing credential exfiltration through config files is important, but this is a medium-severity issue since the user controls their own config file.

**Independent Test**: Can be fully tested by creating a config file with `${HOME}` and `${TRINO_HOST}` references and verifying only the `TRINO_*` variable is expanded.

**Acceptance Scenarios**:

1. **Given** a config file containing `host=${TRINO_HOST}`, **When** the config is parsed, **Then** the `TRINO_HOST` environment variable value is used for the host.
2. **Given** a config file containing `host=${HOME}`, **When** the config is parsed, **Then** a warning is printed to stderr about unsupported variable reference and the value is left unexpanded or treated as empty.

---

### User Story 5 - Pagination Safety Limit (Priority: P2)

A user queries a Trino server that returns a very large result set or a malicious/buggy server that keeps returning the same `nextUri`. Today the CLI will follow pagination indefinitely, consuming unbounded memory. After this fix, the pagination loop has a maximum page limit and the CLI exits with a clear error if exceeded.

**Why this priority**: Unbounded memory growth is a reliability issue, but it requires an extremely large or malicious server to trigger.

**Independent Test**: Can be fully tested by mocking a Trino client that returns many paginated responses and verifying the loop stops at the safety limit.

**Acceptance Scenarios**:

1. **Given** a Trino server that returns more than the maximum allowed pages, **When** the CLI follows pagination, **Then** it stops after the maximum and returns an error.
2. **Given** a normal query result that fits within the page limit, **When** the CLI follows pagination, **Then** all results are returned normally.

---

### User Story 6 - DDL/DML Detection Accuracy (Priority: P3)

A user runs a query like `SELECT * FROM deleted_items`. The current prefix-based check incorrectly rejects this because `"DELETE"` matches as a prefix of `"deleted_items"`. After this fix, the check requires a word boundary so only actual DDL/DML statements are blocked.

**Why this priority**: False positives on valid queries are annoying but the workaround is to just use the correct query syntax. This is a low-severity logic bug.

**Independent Test**: Can be fully tested by running `--query "SELECT * FROM deleted_items"` and verifying it executes successfully.

**Acceptance Scenarios**:

1. **Given** a query starting with `SELECT * FROM deleted_items`, **When** the query is executed, **Then** it is accepted as a valid query and not rejected as DDL/DML.
2. **Given** a query starting with `DELETE FROM table`, **When** the query is executed, **Then** it is rejected with the unsupported statement error.

---

### User Story 7 - LIMIT Clause Detection Accuracy (Priority: P3)

A user runs a query containing the word "LIMIT" in a string literal (e.g., `WHERE text = 'speed limit'`). The current naive `strings.Contains` check incorrectly skips appending the default LIMIT. After this fix, only an actual `LIMIT` clause at the query structure level is detected.

**Why this priority**: This is a low-severity logic bug with an easy workaround (explicitly adding LIMIT).

**Independent Test**: Can be fully tested by running a query with "limit" in a string literal and verifying the default LIMIT is still appended.

**Acceptance Scenarios**:

1. **Given** a query `SELECT * FROM t WHERE name = 'speed limit'` with no LIMIT clause, **When** the limit is applied, **Then** the default LIMIT is appended to the query.
2. **Given** a query `SELECT * FROM t LIMIT 50`, **When** the limit is applied, **Then** the existing LIMIT is preserved and no duplicate is added.

---

### User Story 8 - Panic Guard in Error Message (Priority: P3)

A user triggers an `UnsupportedStatementError` with an empty or whitespace-only query string. The `Error()` method calls `strings.Fields(trimmed)[0]` which panics on an empty slice. After this fix, the method handles the edge case gracefully.

**Why this priority**: This is a low-severity bug that is unlikely to be triggered in practice but could cause a panic.

**Independent Test**: Can be fully tested by constructing an `UnsupportedStatementError` with an empty query string and calling `Error()` without panic.

**Acceptance Scenarios**:

1. **Given** an `UnsupportedStatementError` with an empty query string, **When** `Error()` is called, **Then** it returns a fallback message without panicking.
2. **Given** an `UnsupportedStatementError` with query `"  "` (whitespace only), **When** `Error()` is called, **Then** it returns a fallback message without panicking.

---

### Edge Cases

- What happens when a catalog/schema/table name contains only special characters (e.g., `"`)?
- What happens when the HTTP timeout is set to 0 (disabled)?
- What happens when a config file references a `TRINO_*` variable that is not set?
- What happens when pagination returns exactly the maximum number of pages?
- What happens when a query starts with a comment before a DDL keyword (e.g., `/* comment */ DROP TABLE x`)?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST quote all SQL identifiers (catalog, schema, table names) using Trino's double-quote identifier syntax (`"identifier"`) with embedded double-quote escaping (`""`) before interpolation into any query string.
- **FR-002**: The system MUST set a configurable HTTP client timeout with a sensible default (60 seconds) to prevent indefinite hangs on unresponsive servers. The timeout MUST be configurable via `--timeout` CLI flag, `TRINO_TIMEOUT` environment variable, and `timeout` config file key, following the existing precedence pattern (flags > env > config file > defaults).
- **FR-003**: The system MUST warn the user via stderr when `--password` is provided without `--ssl`, indicating credentials will be sent over an unencrypted connection.
- **FR-004**: The system MUST restrict environment variable expansion in config files to only `TRINO_*` prefixed variables. References to non-`TRINO_*` variables MUST produce a warning and be left unexpanded.
- **FR-005**: The system MUST enforce a maximum pagination limit (1000 pages) when following Trino's `nextUri` protocol, returning a clear error if exceeded.
- **FR-006**: The system MUST use word-boundary-aware matching for DDL/DML statement detection so that queries containing DDL keywords as substrings of identifiers are not incorrectly rejected.
- **FR-007**: The system MUST detect existing LIMIT clauses in queries by checking for the keyword at the query structure level (not a simple substring search), so that "LIMIT" appearing in string literals does not prevent the default LIMIT from being appended.
- **FR-008**: The system MUST handle empty or whitespace-only query strings in `UnsupportedStatementError.Error()` without panicking, returning a fallback message like "Unsupported statement type: unknown".
- **FR-009**: Existing behavior for all current valid inputs MUST remain unchanged — this is a fix-only feature with no breaking changes.

### Key Entities *(include if feature involves data)*

- **SQL Identifier**: A catalog, schema, or table name that may contain special characters requiring quoting before use in SQL queries.
- **Config Variable Reference**: An `${ENV_VAR}` syntax token in a config file that undergoes environment variable expansion during parsing.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: All 10 identified vulnerabilities and bugs are resolved with no regression in existing functionality (all existing tests pass).
- **SC-002**: The CLI never hangs indefinitely — every HTTP request completes or times out within the configured duration.
- **SC-003**: No SQL injection is possible through any CLI flag or discovered identifier value.
- **SC-004**: Users receive actionable warnings for insecure configurations (plaintext credentials, unrecognized variable references).
- **SC-005**: All edge cases from the audit report produce graceful errors rather than panics or hangs.

## Clarifications

### Session 2026-04-18

- Q: How should users configure the HTTP timeout value? → A: Add `--timeout` flag + `TRINO_TIMEOUT` env var + `timeout` config key (consistent with existing config pattern: flags > env > config file > defaults).

## Assumptions

- The Trino server follows standard identifier quoting rules (double-quote with `""` escape).
- A 60-second default HTTP timeout is reasonable for most Trino query workloads; users who need longer can configure it via `--timeout`, `TRINO_TIMEOUT`, or `timeout` in the config file.
- The pagination safety limit of 1000 pages is sufficient for all legitimate queries.
- Breaking the existing CLI interface (flags, defaults, output format) is not acceptable — all fixes must be backward-compatible.
- Users who put non-`TRINO_*` variable references in config files will be notified via warning but the config will still be loaded.
