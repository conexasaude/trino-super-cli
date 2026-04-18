# Feature Specification: Environment Variable Connection Configuration

**Feature Branch**: `010-env-var-connection`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "We can use environment variables to connect trino. Both in config.properties or in the system. If the environment variable is set, we dont need to parse the flags."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Connect Using Only Environment Variables (Priority: P1)

A user sets TRINO_HOST, TRINO_USER, and TRINO_PASSWORD in their shell environment and runs `trino-super-cli --query "SELECT 1"` without providing any connection flags. The tool reads the connection details from environment variables and executes the query successfully.

**Why this priority**: This is the core value proposition — eliminating the need to repeat connection flags on every invocation for users who work with the same Trino cluster regularly.

**Independent Test**: Can be fully tested by exporting TRINO_HOST, TRINO_USER, TRINO_PASSWORD and running a simple query with no flags. Delivers immediate value by removing repetitive flag typing.

**Acceptance Scenarios**:

1. **Given** environment variables TRINO_HOST, TRINO_USER, TRINO_PASSWORD are set, **When** user runs `trino-super-cli --query "SELECT 1"` with no connection flags, **Then** the query executes successfully using environment variable values
2. **Given** only TRINO_HOST and TRINO_USER are set, **When** user runs `trino-super-cli --password secret --query "SELECT 1"`, **Then** host and user come from environment, password comes from the flag
3. **Given** no connection flags or environment variables are set, **When** user runs `trino-super-cli --query "SELECT 1"`, **Then** the tool reports missing required configuration with a helpful error message mentioning both flags and environment variables

---

### User Story 2 - Environment Variables in Config File (Priority: P2)

A user wants to reference environment variables inside their config.properties file using `${ENV_VAR}` syntax. This allows sharing a config file across environments where host or credentials differ, with the actual values stored in environment variables.

**Why this priority**: Enables team-shared config templates and avoids storing sensitive credentials in plain text files. Extends the existing config file mechanism users already know.

**Independent Test**: Can be tested by writing a config.properties with `${TRINO_HOST}` syntax and verifying the resolved values are used correctly.

**Acceptance Scenarios**:

1. **Given** config.properties contains `host=${TRINO_HOST}` and TRINO_HOST is set to `trino.prod.example.com`, **When** user runs `trino-super-cli --query "SELECT 1"`, **Then** the tool connects to `trino.prod.example.com`
2. **Given** config.properties contains `password=${TRINO_PASSWORD}` and TRINO_PASSWORD is not set, **When** user runs `trino-super-cli --query "SELECT 1"`, **Then** the tool treats the password as empty (as if the line were absent)
3. **Given** config.properties contains `host=${TRINO_HOST}` and TRINO_HOST is set, **When** user also passes `--host override.example.com`, **Then** the CLI flag takes precedence and connects to `override.example.com`

---

### User Story 3 - Full Configuration via Environment Variables (Priority: P3)

A user sets all optional connection parameters (TRINO_PORT, TRINO_SSL, TRINO_INSECURE, TRINO_CATALOG, TRINO_SCHEMA, TRINO_FORMAT) via environment variables to fully configure the tool without any flags or config file.

**Why this priority**: Completes the environment variable coverage for power users and CI/CD pipelines where all configuration is managed through the environment.

**Independent Test**: Can be tested by exporting all TRINO_* variables and running the tool with zero flags.

**Acceptance Scenarios**:

1. **Given** TRINO_PORT=8443 and TRINO_SSL=true are set, **When** user runs `trino-super-cli --query "SELECT 1"`, **Then** the tool connects using HTTPS on port 8443
2. **Given** TRINO_CATALOG=hive and TRINO_SCHEMA=default are set, **When** user runs `trino-super-cli --action list-tables`, **Then** the action uses catalog=hive and schema=default
3. **Given** TRINO_FORMAT=table is set, **When** user runs `trino-super-cli --query "SELECT 1"`, **Then** output is formatted as a table instead of JSON

---

### Edge Cases

- What happens when an environment variable is set to an empty string? It should be treated as unset.
- What happens when `${SOME_VAR}` in config.properties references a variable that doesn't exist? It should resolve to empty string (treated as unset).
- What happens when a config file value contains `${}` with no variable name? It should be treated as a literal string.
- What happens when TRINO_PORT is set to a non-numeric value? The tool should report a clear validation error.
- What happens when TRINO_SSL or TRINO_INSECURE is set to a non-boolean value? The tool should report a clear validation error.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The tool MUST recognize the following environment variables for connection configuration: TRINO_HOST, TRINO_USER, TRINO_PASSWORD, TRINO_PORT, TRINO_SSL, TRINO_INSECURE, TRINO_CATALOG, TRINO_SCHEMA, TRINO_FORMAT
- **FR-002**: Configuration precedence MUST be: CLI flags > environment variables > config file values > built-in defaults
- **FR-003**: The tool MUST support `${ENV_VAR}` syntax in config.properties values, resolving them to the corresponding environment variable at runtime
- **FR-004**: When an environment variable referenced in config.properties is not set, the tool MUST treat the value as empty (equivalent to the property being unset)
- **FR-005**: Empty-string environment variables MUST be treated as unset (same behavior as if the variable was not defined)
- **FR-006**: The tool MUST validate environment variable values the same way it validates config file values (e.g., TRINO_PORT must be numeric, TRINO_SSL must be boolean)
- **FR-007**: Error messages for missing required configuration MUST mention both CLI flags and environment variable alternatives
- **FR-008**: The tool MUST NOT require CLI flags for connection when the corresponding environment variables are set

### Key Entities *(include if feature involves data)*

- **Environment Variable Mapping**: Maps TRINO_* environment variable names to internal configuration fields (host, user, password, port, ssl, insecure, catalog, schema, format)
- **Config Variable Resolution**: Process of expanding `${VAR}` references within config.properties values using the system environment

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can run any tool command (query or action) with zero CLI flags when all required environment variables are set
- **SC-002**: Users can define a single config.properties template with `${TRINO_*}` references and share it across team members with different credentials
- **SC-003**: 100% of connection parameters that accept CLI flags also accept environment variable configuration
- **SC-004**: Users discover the environment variable option naturally through error messages when required flags are missing
- **SC-005**: Existing users who use only CLI flags and config files experience no change in behavior

## Assumptions

- Environment variable names follow the TRINO_ prefix convention, matching the pattern established by many database CLI tools (e.g., PGPASSWORD, MYSQL_HOST)
- The `${VAR}` syntax in config.properties follows the standard shell variable expansion pattern familiar to most users
- Users who set TRINO_PASSWORD as an environment variable understand the security implications of environment variable visibility (e.g., visible in /proc on Linux)
- The config.properties file is not expected to support nested variable expansion (e.g., `${${VAR}}`) — only single-level resolution is needed
- The feature does not introduce a new config file format — it extends the existing key=value format with optional variable references
