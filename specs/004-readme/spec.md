# Feature Specification: Project README

**Feature Branch**: `004-readme`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "Create a readme with the instructions"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Quick Start Guide (Priority: P1)

A new user discovers the trino-super-cli project and wants to understand what it does, install it, and run their first command within minutes. They open the README and find a concise description, installation steps, and a working example.

**Why this priority**: Without a README, users cannot discover, install, or use the tool. This is the single most important document for adoption.

**Independent Test**: Can be fully tested by asking a developer unfamiliar with the project to read the README and successfully install and run the tool against a Trino cluster.

**Acceptance Scenarios**:

1. **Given** a developer visits the repository, **When** they read the README, **Then** they understand the tool's purpose (a CLI for querying and exploring Trino clusters)
2. **Given** a developer has the required build tooling, **When** they follow the installation steps, **Then** they can build and run the tool
3. **Given** a developer has access to a running Trino cluster, **When** they follow the quick start example, **Then** they get results from their first query or action

---

### User Story 2 - Reference Documentation (Priority: P2)

A user who has already installed the tool wants to look up available flags, actions, config file format, and output formats without reading source code or running --help.

**Why this priority**: After initial adoption, users need a reference they can bookmark and search. This reduces friction for daily usage.

**Independent Test**: Can be tested by giving an experienced user a task (e.g., "list all tables in a specific schema") and verifying they can find the correct command from the README alone.

**Acceptance Scenarios**:

1. **Given** a user wants to list schemas, **When** they consult the Actions section, **Then** they find the exact command with all required flags
2. **Given** a user wants to use a config file, **When** they read the Configuration section, **Then** they know the file format, location, and precedence rules
3. **Given** a user wants JSON output, **When** they read the Output Formats section, **Then** they understand how to switch between table and JSON formats

---

### User Story 3 - Project Overview for Contributors (Priority: P3)

A potential contributor wants to understand the project's structure and how to run tests so they can submit changes.

**Why this priority**: A healthy project needs contributors. Lower priority than user-facing docs since most interactions are user-facing.

**Independent Test**: Can be tested by asking a new contributor to clone the repo, run the test suite, and find the relevant source files for a given feature.

**Acceptance Scenarios**:

1. **Given** a developer clones the repo, **When** they read the Development section, **Then** they can run the full test suite
2. **Given** a developer wants to add a new action, **When** they read the project structure, **Then** they know which packages to modify

---

### Edge Cases

- What happens when a user's Trino cluster requires TLS? The README should mention --ssl and --insecure flags.
- What happens when a user has credentials in a config file but wants to override one flag? The README should explain precedence rules.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The README MUST contain a one-sentence description of what the tool does
- **FR-002**: The README MUST include installation instructions (building from source)
- **FR-003**: The README MUST include a quick start example demonstrating how to connect to a Trino cluster and execute a query or action
- **FR-004**: The README MUST document all five available actions (list-catalogs, list-schemas, list-tables, describe, scrape) with example commands
- **FR-005**: The README MUST document the config file format (key=value properties), default location, and flag precedence rules
- **FR-006**: The README MUST document both output formats (table and JSON) with examples of when each is appropriate
- **FR-007**: The README MUST document all CLI flags organized by category (required, query, action, optional, meta)
- **FR-008**: The README MUST include a project structure overview showing the package layout
- **FR-009**: The README MUST include instructions for running the test suite
- **FR-010**: The README MUST document query mode (running arbitrary SQL) alongside action mode

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A developer unfamiliar with the project can go from reading the README to executing their first command in under 5 minutes
- **SC-002**: All CLI flags documented in the tool's help output are present in the README
- **SC-003**: Every action type has at least one working example command
- **SC-004**: The README renders correctly as valid Markdown on GitHub

## Assumptions

- Users have the required build tooling installed for building from source
- Users have access to a Trino cluster or understand what Trino is
- The README is the primary entry point for the repository on GitHub
- No binary distribution exists yet; users build from source
- The tool is used primarily by data engineers and developers familiar with SQL
