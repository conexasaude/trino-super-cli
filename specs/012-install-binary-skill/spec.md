# Feature Specification: Binary Install Skill

**Feature Branch**: `012-install-binary-skill`
**Created**: 2026-04-20
**Status**: Draft
**Input**: User description: "Create a new skill to install the binary builded here in /bin. Making it correctly the use of the query skill in trino. Make a appointment in the original skill about the installation (if not installed, install) or use the skill to make it so."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Automatic Binary Installation via Skill (Priority: P1)

A user invokes the trino-query skill to run a query against a Trino cluster. The skill detects that the `trino-super-cli` binary is not yet available (not in `./bin/` and not on PATH). Instead of failing, the skill automatically triggers the install process: it builds the binary from source and places it in `./bin/trino-super-cli` so the query can proceed without manual intervention.

**Why this priority**: This is the core value proposition — a seamless experience where the user never has to manually build or install the binary. The trino-query skill should "just work" by ensuring the binary is available.

**Independent Test**: Can be fully tested by removing the binary, invoking the trino-query skill, and verifying the binary is built and the query executes successfully.

**Acceptance Scenarios**:

1. **Given** the binary does not exist in `./bin/` or on PATH, **When** the trino-query skill is invoked, **Then** the install skill is automatically triggered, the binary is built from source, and the query executes successfully.
2. **Given** the binary already exists in `./bin/`, **When** the trino-query skill is invoked, **Then** no installation occurs and the query proceeds using the existing binary.
3. **Given** the binary is installed on PATH, **When** the trino-query skill is invoked, **Then** no installation occurs and the query proceeds using the system binary.

---

### User Story 2 - Explicit Binary Installation via Dedicated Skill (Priority: P2)

A user explicitly invokes the `install-binary` skill to build and install the `trino-super-cli` binary. The skill builds the binary using the project's build system and optionally installs it system-wide (to `/usr/local/bin/`). The user can choose between a local install (repo `./bin/`) or a global install.

**Why this priority**: Provides explicit control for users who want to set up the binary independently of the query skill. Useful for initial setup, CI environments, or updating an existing installation.

**Independent Test**: Can be fully tested by invoking the install skill directly and verifying the binary appears in the expected location with correct version information.

**Acceptance Scenarios**:

1. **Given** the project source code is available, **When** the user invokes the install skill with local mode, **Then** the binary is built and placed at `./bin/trino-super-cli`.
2. **Given** the project source code is available, **When** the user invokes the install skill with global mode, **Then** the binary is built and installed to `/usr/local/bin/trino-super-cli`.
3. **Given** the binary already exists, **When** the user invokes the install skill, **Then** the binary is rebuilt (overwritten) with the latest source code.

---

### User Story 3 - Cross-Platform Build Support (Priority: P3)

A user on any supported platform (Linux amd64, Windows amd64) invokes the install skill and receives a binary matching their platform. The skill detects the current OS/architecture and builds accordingly.

**Why this priority**: Extends the install experience to all supported platforms, ensuring consistency across environments.

**Independent Test**: Can be tested by running the install skill on different platforms and verifying the correct binary artifact is produced.

**Acceptance Scenarios**:

1. **Given** the user is on Linux amd64, **When** the install skill is invoked, **Then** a Linux-compatible binary is produced.
2. **Given** the user is on Windows amd64, **When** the install skill is invoked, **Then** a Windows-compatible binary is produced.

---

### Edge Cases

- What happens when Go is not installed on the system? The skill should detect the missing dependency and report a clear error with installation instructions.
- What happens when the build fails (compilation error)? The skill should surface the build error and not proceed with the query.
- What happens when the user lacks write permissions for `/usr/local/bin/`? The skill should suggest using elevated permissions or falling back to local install.
- What happens when the binary exists but is outdated? The rebuild always uses the latest source, overwriting the previous binary.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST provide a dedicated `install-binary` skill that builds the `trino-super-cli` binary from source.
- **FR-002**: The `install-binary` skill MUST place the built binary at `./bin/trino-super-cli` (local install) by default.
- **FR-003**: The `install-binary` skill MUST support a global install option that copies the binary to `/usr/local/bin/trino-super-cli`.
- **FR-004**: The `install-binary` skill MUST detect the current platform and build the correct binary variant (Linux amd64 or Windows amd64).
- **FR-005**: The `install-binary` skill MUST validate that Go is installed and available before attempting a build.
- **FR-006**: The `install-binary` skill MUST report clear error messages when prerequisites are missing (e.g., Go not installed, build failure).
- **FR-007**: The trino-query skill MUST check for binary availability before executing any query or action.
- **FR-008**: The trino-query skill MUST automatically trigger the `install-binary` skill when the binary is not found (neither in `./bin/` nor on PATH).
- **FR-009**: The trino-query skill MUST use the locally built binary (`./bin/trino-super-cli`) with preference over the PATH-installed binary.
- **FR-010**: The binary availability check MUST consider both `./bin/trino-super-cli` (local) and `trino-super-cli` (PATH) as valid locations.

### Key Entities

- **Binary Artifact**: The compiled `trino-super-cli` executable, produced by building from source. Attributes: file path, platform, version (injected at build time).
- **Install Location**: Where the binary is placed after build. Two variants: local (`./bin/trino-super-cli`) and global (`/usr/local/bin/trino-super-cli`).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A user can invoke the trino-query skill on a fresh clone (no binary) and have it automatically build and execute without any manual steps.
- **SC-002**: The `install-binary` skill produces a working binary in under 30 seconds on a standard development machine.
- **SC-003**: The binary availability check adds negligible overhead (under 1 second) to the trino-query skill when the binary already exists.
- **SC-004**: 100% of users who invoke the trino-query skill can successfully execute queries regardless of whether the binary was pre-installed.

## Assumptions

- Users have Go 1.25.0+ installed and available on PATH, as the project requires it for building.
- The project is being used from within the repository directory (where `./bin/` and `Makefile` exist).
- Global install to `/usr/local/bin/` may require elevated permissions.
- The existing `make build` and `make install` targets in the Makefile are the canonical build and install mechanisms.
- The trino-query skill's existing binary resolution logic (`./bin/trino-super-cli` first, then PATH) will be preserved as the preferred order.
