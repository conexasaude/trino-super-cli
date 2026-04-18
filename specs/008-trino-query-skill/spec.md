# Feature Specification: Trino Query AI Agent Skill

**Feature Branch**: `008-trino-query-skill`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "create a skill to be used for AI agents. Use the binary builded and all options to configure. The skill is trino-query, make a description to use to query trino clusters and make it available for analisys in sql query."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Query Trino via AI Agent (Priority: P1)

An AI agent user needs to run a SQL query against a Trino cluster and receive structured results for analysis. The user invokes the `trino-query` skill with a SQL statement, and the skill executes it through the pre-built binary, returning the results in a format the agent can interpret, summarize, and analyze.

**Why this priority**: This is the core value proposition — enabling AI agents to query Trino directly. Without this, no other scenarios matter.

**Independent Test**: Can be fully tested by invoking the skill with a simple query like `SELECT 1` and verifying the agent receives structured, parseable results back.

**Acceptance Scenarios**:

1. **Given** a Trino cluster is accessible, **When** the AI agent invokes the trino-query skill with a SELECT query, **Then** results are returned in a structured format (JSON) that the agent can parse and reason about.
2. **Given** a Trino cluster is accessible, **When** the AI agent invokes the trino-query skill with a query that returns zero rows, **Then** the skill returns an empty result set without errors.
3. **Given** the Trino cluster is unreachable, **When** the AI agent invokes the trino-query skill, **Then** a clear error message is returned describing the connection failure so the agent can inform the user.

---

### User Story 2 - Discover Cluster Metadata via AI Agent (Priority: P2)

An AI agent user wants to explore what data is available in a Trino cluster before writing queries. The user invokes the skill with an action parameter (list-catalogs, list-schemas, list-tables, describe, scrape) and the skill returns metadata about the cluster structure, enabling the agent to understand what catalogs, schemas, tables, and columns exist.

**Why this priority**: Metadata discovery is essential for agents to autonomously navigate unknown clusters and construct meaningful queries, but it depends on the query capability existing first.

**Independent Test**: Can be fully tested by invoking the skill with `--action list-catalogs` and verifying the agent receives a list of available catalogs.

**Acceptance Scenarios**:

1. **Given** a Trino cluster is accessible, **When** the agent invokes the skill with the list-catalogs action, **Then** all available catalogs are returned in a structured format.
2. **Given** a catalog name, **When** the agent invokes the skill with the list-schemas action, **Then** all schemas within that catalog are returned.
3. **Given** a catalog and schema, **When** the agent invokes the skill with the list-tables action, **Then** all tables and views (with type distinction and comments) are returned.
4. **Given** a catalog, schema, and table, **When** the agent invokes the skill with the describe action, **Then** column names, types, and comments are returned.
5. **Given** no parameters, **When** the agent invokes the skill with the scrape action, **Then** a full cluster inventory including all catalogs, schemas, tables, and columns is returned.

---

### User Story 3 - Configure Connection Parameters (Priority: P3)

An AI agent user needs to connect to different Trino clusters with varying connection parameters (host, port, SSL, authentication). The skill exposes all connection options so the agent can target any Trino environment without manual configuration changes.

**Why this priority**: Configuration flexibility is needed for real-world use across multiple environments, but a single working connection is sufficient for initial value.

**Independent Test**: Can be fully tested by connecting to a cluster with custom host, port, user, password, and SSL settings, then running a query.

**Acceptance Scenarios**:

1. **Given** valid connection credentials, **When** the agent specifies host, user, and password, **Then** the skill connects successfully and returns query results.
2. **Given** a cluster requires HTTPS, **When** the agent enables SSL and optionally skips certificate verification, **Then** the skill connects over HTTPS successfully.
3. **Given** a non-default port, **When** the agent specifies a custom port, **Then** the skill connects to the correct port.
4. **Given** a config file exists at the default path, **When** the agent does not specify connection flags, **Then** the skill reads connection settings from the config file.

---

### Edge Cases

- What happens when the query contains syntax errors? The skill should return a clear error message from Trino so the agent can correct the query.
- What happens when authentication credentials are invalid? The skill should return an authentication error with guidance to verify credentials.
- What happens when a required parameter for an action is missing (e.g., list-tables without --schema)? The skill should return a validation error indicating which parameter is missing.
- What happens when a query returns a very large result set? The skill applies a default row limit (200) to prevent excessive output, and the agent can override it.
- What happens when an unsupported statement type is used (e.g., INSERT, DELETE)? The skill should return an error indicating only SELECT and utility statements are supported.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The skill MUST provide a `trino-query` invocation that AI agents can use to execute SQL queries against a Trino cluster.
- **FR-002**: The skill MUST accept all connection parameters: host, port, user, password, ssl, insecure, catalog, and schema.
- **FR-003**: The skill MUST support query mode where a SQL statement is provided and results are returned in JSON format suitable for agent consumption.
- **FR-004**: The skill MUST support action mode with all five discovery actions: list-catalogs, list-schemas, list-tables, describe, and scrape.
- **FR-005**: The skill MUST return results in JSON format by default for query mode so agents can parse and reason about the data.
- **FR-006**: The skill MUST support table format output for action mode results, suitable for display to the user.
- **FR-007**: The skill MUST apply a configurable row limit to query results, with a sensible default (200 rows).
- **FR-008**: The skill MUST support config file-based connection settings with CLI flags taking precedence.
- **FR-009**: The skill MUST return clear, actionable error messages for connection failures, authentication errors, query errors, and missing parameters.
- **FR-010**: The skill description MUST clearly explain all available parameters, actions, and output formats so the AI agent can make autonomous decisions about how to use it.
- **FR-011**: The skill MUST include a prerequisites section covering how to build and install the binary (build command, binary location, config file setup).
- **FR-012**: The skill MUST include comprehensive usage documentation as its main body, covering all flags, actions, output formats, error handling, and examples (basic query, metadata discovery, connection with SSL).

### Key Entities

- **Skill Definition**: The AI agent skill descriptor containing the skill name, description, and instructions. It wraps the binary and exposes all its flags as agent-callable parameters.
- **Connection Configuration**: The set of parameters needed to reach a Trino cluster (host, port, user, password, SSL settings). Can come from CLI flags or a config file.
- **Query Result**: The structured output from a query execution — an array of JSON objects (rows) with column names as keys.
- **Discovery Result**: The structured output from a metadata action — varies by action type (list of catalogs, list of schemas, table details, column details, or full inventory).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An AI agent can successfully execute a SQL query against a Trino cluster and receive structured results without any manual intervention from the user beyond providing connection details.
- **SC-002**: An AI agent can discover all catalogs, schemas, tables, and columns in a Trino cluster using only the skill's action mode.
- **SC-003**: All error conditions (connection failure, auth failure, invalid query, missing parameters) produce messages that allow the AI agent to either self-correct or clearly inform the user of the issue.
- **SC-004**: The skill description is self-contained enough that an AI agent reading it for the first time can successfully construct valid invocations without external documentation.

## Clarifications

### Session 2026-04-17

- Q: Where should the skill files be located and how should skills be distributed? → A: A `skills/` folder at the repository root serves as the installation source. This repo is used to install the skills for agents.
- Q: How should the skill be discovered by agents? → A: The `skills/` folder is self-contained — agents discover it because this repo is in the workspace.
- Q: Should the skill content focus on installation or usage? → A: Both — brief installation prerequisites section, then comprehensive usage documentation as the main body.

## Assumptions

- The trino-super-cli binary is already built and available on the system PATH or at a known location.
- Users invoking the skill through an AI agent have valid Trino cluster credentials.
- The skill is intended for use with Claude Code (or compatible AI agent platforms) and follows the standard skill definition format.
- The skill wraps the existing binary — no changes to the binary itself are required for this feature.
- JSON is the primary output format for agent consumption, as it is the most machine-parseable format available.
- The default row limit of 200 is appropriate for AI agent contexts to avoid overwhelming the conversation context window.
- The skill will be distributed from a `skills/` directory at the repository root, using this repository as the installation source for agent skills.
