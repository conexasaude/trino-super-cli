# Feature Specification: Trino Config File

**Feature Branch**: `002-config-file`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "I want to add a config property file to parse all trino configuration."

## User Scenarios & Testing

### User Story 1 - Load Connection Settings from a Config File (Priority: P1)

A data engineer repeatedly runs queries against the same Trino cluster and is
tired of passing --host, --port, --user, and --password on every invocation.
They create a config file with their connection details and the tool reads it
automatically, so they only need to provide the query.

**Why this priority**: This is the core value — eliminating repetitive flag
passing. Without file loading, the config file feature has no purpose.

**Independent Test**: Can be tested by creating a config file with valid
connection settings and running the CLI with only a --query flag, verifying
that the tool connects successfully using the file's values.

**Acceptance Scenarios**:

1. **Given** a config file at the default location with host, port, user, and
   password set, **When** the user runs the CLI with only `--query "SELECT 1"`,
   **Then** the tool reads the config file, connects to Trino, and returns JSON
   results.
2. **Given** a config file at a custom path, **When** the user runs the CLI
   with `--config /path/to/config --query "SELECT 1"`, **Then** the tool reads
   the specified config file and connects successfully.
3. **Given** a config file with only host and user (no password), **When** the
   user runs the CLI with `--password secret --query "SELECT 1"`, **Then** the
   tool combines the file's host and user with the flag-provided password and
   connects successfully.
4. **Given** a config file with SSL, catalog, and schema settings, **When** the
   user runs a query without those flags, **Then** the tool uses the config
   file values for SSL, catalog, and schema.

---

### User Story 2 - CLI Flags Override Config File Values (Priority: P2)

A user has a config file with default connection settings but needs to connect
to a different cluster or use different credentials for a single query. They
override specific values via CLI flags without modifying the config file.

**Why this priority**: Override behavior is essential for the config file to be
practical — without it, users would need multiple config files or to edit the
file for one-off changes.

**Independent Test**: Can be tested by creating a config file with one set of
credentials and overriding specific fields via CLI flags, verifying the
overrides take effect.

**Acceptance Scenarios**:

1. **Given** a config file with host=prod-trino.example.com, **When** the user
   runs `--host dev-trino.example.com --query "SELECT 1"`, **Then** the tool
   connects to dev-trino.example.com (flag overrides file).
2. **Given** a config file with user=admin and password=secret, **When** the
   user runs `--user readonly --query "SELECT 1"`, **Then** the tool uses
   user=readonly from the flag and password=secret from the config file.
3. **Given** a config file with ssl=true, **When** the user runs `--query
   "SELECT 1"` without --ssl flag, **Then** the tool uses ssl=true from the
   config file.

---

### User Story 3 - Validate and Guide Config File Usage (Priority: P3)

A new user wants to know what the config file should look like and where to
place it. They receive clear guidance from the tool when the config file has
errors or is missing.

**Why this priority**: Discoverability and error messaging improve the user
experience but are not blocking for core functionality.

**Independent Test**: Can be tested by providing a malformed config file and
verifying error messages, and by checking --help output documents the config
file.

**Acceptance Scenarios**:

1. **Given** a config file with invalid syntax (e.g., malformed key=value
   line), **When** the user runs the CLI, **Then** the tool prints a clear
   error to stderr identifying the file, line number, and nature of the
   problem, and exits with code 1.
2. **Given** a config file with an unrecognized property, **When** the user
   runs the CLI, **Then** the tool prints a warning to stderr identifying the
   unknown property and continues with valid properties.
3. **Given** the user runs `--help`, **Then** the help text documents the
   config file location, format, available properties, and precedence rules.

---

### Edge Cases

- What happens when both the config file and CLI flags set the same property?
  CLI flags MUST take precedence over config file values.
- What happens when the config file is unreadable (permissions)? The tool MUST
  print an error to stderr and exit with code 1.
- What happens when the --config path points to a non-existent file? The tool
  MUST print an error to stderr and exit with code 2.
- What happens when the default config file does not exist but --config is not
  provided? The tool MUST proceed normally using only CLI flags (no error).
- What happens when the config file contains empty values (e.g., `password=`)?
  Empty values in the config file MUST be treated as if the property was not
  set — CLI flags or defaults apply.

## Requirements

### Functional Requirements

- **FR-001**: The tool MUST read connection settings from a configuration file
  in key=value (properties) format.
- **FR-002**: The tool MUST support the following properties in the config
  file: host, port, ssl, insecure, catalog, schema, user, password, format.
- **FR-003**: The tool MUST look for a default config file at
  `~/.trino-super-cli/config.properties`.
- **FR-004**: The tool MUST accept a `--config` flag to specify a custom config
  file path, overriding the default location.
- **FR-005**: CLI flags MUST take precedence over config file values. When a
  property is set in both the config file and via a CLI flag, the CLI flag
  value MUST be used.
- **FR-006**: Config file values MUST be used as defaults for any flag not
  explicitly provided on the command line.
- **FR-007**: If the default config file does not exist, the tool MUST proceed
  using only CLI flags without error.
- **FR-008**: If a config file is specified via `--config` but does not exist
  or is unreadable, the tool MUST print an error to stderr and exit with code
  2.
- **FR-009**: The tool MUST ignore lines starting with `#` as comments in the
  config file.
- **FR-010**: The tool MUST ignore blank lines in the config file.
- **FR-011**: The tool MUST report a clear error for malformed lines in the
  config file (lines without an `=` sign), including the file path and line
  number.
- **FR-012**: The tool MUST print a warning to stderr for unrecognized
  property names in the config file.
- **FR-013**: The `query` property MUST NOT be supported in the config file —
  queries are only provided via the `--query` flag or stdin.
- **FR-014**: The tool MUST update the help text to document the config file
  location, format, and precedence rules.

### Key Entities

- **ConfigFile**: A properties-format file containing key=value pairs for
  Trino connection settings. Located at a default path or specified via
  --config flag.
- **MergedConfig**: The final effective configuration after merging config file
  values with CLI flags, where CLI flags take precedence.

## Success Criteria

### Measurable Outcomes

- **SC-001**: A user can run a query with only `--query` after creating a
  config file, with no other flags needed.
- **SC-002**: Every config file property can be overridden by a single CLI
  flag invocation.
- **SC-003**: A new user can create a valid config file within 2 minutes by
  reading the --help output.
- **SC-004**: The tool produces a clear, actionable error message for any
  malformed config file, identifying the file and line number.
- **SC-005**: Existing workflows (all flags on command line) continue to work
  identically — no breaking changes.

## Assumptions

- The config file uses a simple key=value (Java properties) format, one
  property per line, with `#` comments. This is the most universal and
  human-readable format for configuration files and requires no external
  parsing libraries.
- The default config file location is `~/.trino-super-cli/config.properties`.
  This follows the XDG-like convention of a dot-directory in the user's home.
- Passwords stored in the config file are in plaintext. Environment variable
  support and encrypted storage are future enhancements.
- The `query` property is intentionally excluded from the config file because
  it changes on every invocation and should not be persisted.
- Boolean properties (ssl, insecure) use the values `true` and `false` in the
  config file.
- The --config flag is mutually exclusive with the default config file — if
  --config is provided, only that file is read.
