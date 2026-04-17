# Feature Specification: Trino CLI Connection

**Feature Branch**: `001-trino-cli-connect`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "I want to develop a command line tool (a single executable) to connect in Trino (compute engine). The parameters must be inline. Initially must authenticates using simple user and password. Pass as parameters the: hostname, port, ssl (boolean), catalog, schema, user, password, query and format (output) - Initially the only one format is json."

## User Scenarios & Testing

### User Story 1 - Execute a Query and Get JSON Output (Priority: P1)

A data engineer wants to run an ad-hoc SQL query against a Trino
cluster and receive the results as JSON in stdout, so they can pipe
the output into other tools (jq, scripts, databases) for further
processing.

**Why this priority**: This is the core value proposition — without
query execution, the tool has no purpose. It delivers the fundamental
use case on its own.

**Independent Test**: Can be fully tested by providing all connection
parameters and a valid SQL query to the CLI and verifying JSON output
appears on stdout.

**Acceptance Scenarios**:

1. **Given** a running Trino cluster with known credentials, **When**
   the user runs the CLI with hostname, port, user, password, catalog,
   schema, and a valid SELECT query, **Then** the tool connects,
   executes the query, and prints the result set as valid JSON to
   stdout.
2. **Given** a Trino cluster requiring SSL, **When** the user passes
   `--ssl` flag with connection parameters and a valid query, **Then**
   the tool connects over HTTPS and returns JSON results.
3. **Given** a valid connection but no query results, **When** the
   query returns zero rows, **Then** the tool outputs an empty JSON
   array `[]` to stdout.
4. **Given** catalog and schema are omitted, **When** the user runs
   a query with fully-qualified table names, **Then** the tool
   connects without session catalog/schema and returns results
   normally.
5. **Given** a valid SQL query piped via stdin, **When** the user
   runs `echo "SELECT 1" | trino-super-cli --host ...`, **Then**
   the tool reads the query from stdin and returns JSON results.

---

### User Story 2 - Handle Connection and Query Errors Gracefully (Priority: P2)

A user provides incorrect credentials, an unreachable host, or an
invalid SQL query. The tool MUST report a clear, actionable error
message to stderr and exit with a non-zero code.

**Why this priority**: Error handling is essential for trust and
debugging, but depends on the core connection logic from US1.

**Independent Test**: Can be tested by providing invalid parameters
and verifying error messages and exit codes.

**Acceptance Scenarios**:

1. **Given** incorrect credentials, **When** the user runs the CLI
   with a wrong password, **Then** the tool prints an authentication
   error to stderr with the Trino error details and exits with code 1.
2. **Given** an unreachable hostname, **When** the user runs the CLI,
   **Then** the tool prints a connection refused/timeout error to
   stderr and exits with code 1.
3. **Given** a valid connection but invalid SQL, **When** the query
   contains a syntax error, **Then** the tool prints the Trino error
   message to stderr and exits with code 1.
4. **Given** missing required parameters, **When** the user omits a
   required flag, **Then** the tool prints a usage error to stderr
   listing the missing parameter and exits with code 2.
5. **Given** a DDL or DML statement (INSERT, UPDATE, DELETE, CREATE,
   DROP, ALTER), **When** the user runs the CLI with such a query,
   **Then** the tool prints an error to stderr stating that only
   SELECT and utility statements are supported and exits with code 1.

---

### User Story 3 - Validate and Guide Parameter Usage (Priority: P3)

A new user wants to discover what parameters are available and how to
use the tool. They run the help command and see clear documentation
with examples.

**Why this priority**: Discoverability and onboarding are important
for adoption but are not blocking for core functionality.

**Independent Test**: Can be tested by running `--help` and verifying
all flags are documented with descriptions and examples.

**Acceptance Scenarios**:

1. **Given** the tool is installed, **When** the user runs `--help`,
   **Then** all flags are listed with descriptions, default values,
   and at least one usage example.
2. **Given** the tool is installed, **When** the user runs it with no
   arguments, **Then** the tool prints a short usage summary to stderr
   and exits with code 2.

---

### Edge Cases

- What happens when the Trino query takes longer than expected? The
  tool MUST wait for completion and not impose an arbitrary client-side
  timeout in v1.
- What happens when the query returns a very large result set? The
  tool MUST stream results to stdout as they arrive from Trino.
- What happens when the Trino server disconnects mid-query? The tool
  MUST print a connection lost error to stderr and exit with code 1.
- What happens when both stdout and stderr are redirected? stdout
  MUST contain only the JSON data; stderr MUST contain only
  diagnostics and errors.

## Clarifications

### Session 2026-04-17

- Q: What structure should the JSON output use? → A: Array of row objects with column names as keys: `[{"col1": "val", "col2": 123}, ...]`
- Q: Should the tool support DDL/DML statements? → A: No. Only SELECT and utility statements (SHOW, DESCRIBE) in v1. DDL/DML rejected with an error.
- Q: How should self-signed SSL certificates be handled? → A: Add `--insecure` flag to skip certificate verification (default: verify).
- Q: Are catalog and schema required or optional parameters? → A: Optional — omit if not provided, user qualifies tables in SQL.
- Q: Should the query come only from --query flag or also from stdin? → A: Support both `--query` flag and stdin (mutually exclusive).

## Requirements

### Functional Requirements

- **FR-001**: The tool MUST accept inline command-line parameters for:
  hostname, port, SSL toggle, insecure toggle, catalog (optional),
  schema (optional), user, password, query, and output format.
- **FR-002**: The SQL query MUST be provided via either the
  `--query` flag or stdin. These are mutually exclusive. If both
  are provided, the tool MUST exit with a usage error (code 2). If
  neither is provided, the tool MUST exit with a usage error
  (code 2).
- **FR-003**: The tool MUST authenticate to Trino using username and
  password via HTTP Basic Authentication.
- **FR-004**: The tool MUST connect to Trino using the Trino REST
  API statement endpoint (`/v1/statement`).
- **FR-005**: The tool MUST execute the SQL query provided via the
  `--query` flag or stdin and return results. Only SELECT and utility
  statements (SHOW, DESCRIBE, EXPLAIN) are supported. DDL and DML
  statements MUST be rejected with a clear error message.
- **FR-006**: The tool MUST output query results as a JSON array of
  row objects, where each object uses column names as keys and their
  corresponding values. Example: `[{"name": "Alice", "age": 30}]`.
- **FR-007**: The tool MUST output all errors and diagnostic messages
  to stderr, never to stdout.
- **FR-008**: The tool MUST exit with code 0 on success, code 1 on
  runtime errors, and code 2 on usage/argument errors.
- **FR-009**: The tool MUST support SSL connections when the `--ssl`
  flag is provided. By default, SSL certificates MUST be verified
  against system CAs. When `--insecure` is passed alongside `--ssl`,
  certificate verification MUST be skipped.
- **FR-010**: The tool MUST support the `--format json` flag (the only
  format in v1) and reject unsupported format values with a clear
  error.
- **FR-011**: The tool MUST display help text with all parameters,
  descriptions, and examples when `--help` is invoked.
- **FR-012**: The tool MUST support `--version` to display the
  current version.
- **FR-013**: The tool MUST follow Trino's paginated results protocol,
  fetching all pages before outputting the complete JSON result.
- **FR-014**: Catalog and schema are OPTIONAL parameters. When omitted,
  the tool MUST NOT set a session catalog or schema — the user MUST
  qualify table names in the SQL query (e.g.,
  `SELECT * FROM hive.default.my_table`).

### Key Entities

- **Connection**: Represents the parameters needed to reach a Trino
  cluster (hostname, port, SSL, insecure, catalog, schema, user,
  password).
- **Query**: The SQL statement to execute, provided via the
  `--query` flag or read from stdin.
- **Result**: The query output as a JSON array of row objects, where
  each object maps column names to their values.

## Success Criteria

### Measurable Outcomes

- **SC-001**: Users can execute a query and receive JSON output with
  a single command and no configuration files required.
- **SC-002**: The tool produces valid JSON that can be piped directly
  into `jq` or similar tools without post-processing.
- **SC-003**: Error messages clearly identify the problem (auth,
  connection, syntax) and suggest the likely fix.
- **SC-004**: The tool starts and returns results within 2 seconds
  for simple queries on a local Trino instance.
- **SC-005**: A new user can discover all parameters and run their
  first query within 2 minutes of installation.

## Assumptions

- Trino cluster is already running and accessible at the provided
  hostname and port.
- The default Trino HTTP port is 8080 (used as default for `--port`).
- SSL in v1 means HTTPS with default system CA certificates — no
  custom CA or client certificate support yet. The `--insecure` flag
  allows skipping certificate verification for dev/self-signed certs.
- Password is provided in plaintext on the command line; environment
  variable support is a future enhancement.
- The tool connects, runs one query, outputs the result, and exits —
  it does not maintain an interactive session.
- The `--format` flag defaults to `json` and is the only supported
  format in v1. Additional formats (table, CSV) may be added later.
- The tool handles Trino's statement pagination internally, presenting
  the complete result to the user.
- Only SELECT and utility statements (SHOW, DESCRIBE, EXPLAIN) are
  supported in v1. DDL and DML support is deferred to a future version.
