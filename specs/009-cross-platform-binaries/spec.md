# Feature Specification: Cross-Platform Binaries

**Feature Branch**: `009-cross-platform-binaries`
**Created**: 2026-04-17
**Status**: Draft
**Input**: User description: "make the binaries builded available for windows and linux in /bin dir. Making sure the compiled binaries are working in different SOs"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Build Binaries for Multiple OS (Priority: P1)

A developer wants to build the CLI tool for both Linux and Windows from a single command, producing platform-specific binaries in the `bin/` directory. The build process handles cross-compilation automatically, and the resulting binaries are ready for distribution without additional steps.

**Why this priority**: This is the core value — without cross-compilation working, nothing else matters.

**Independent Test**: Run the build command and verify that two binaries appear in `bin/` — one for Linux and one for Windows — each executable on its target platform.

**Acceptance Scenarios**:

1. **Given** the project source code, **When** the developer runs the build-all command, **Then** binaries for both Linux (amd64) and Windows (amd64) are produced in the `bin/` directory with platform-specific naming.
2. **Given** a Linux binary in `bin/`, **When** executed on a Linux system, **Then** it runs correctly and produces the same output as the current single-platform build.
3. **Given** a Windows binary in `bin/`, **When** executed on a Windows system, **Then** it runs correctly and produces the same output as the current single-platform build.
4. **Given** the build command completes, **When** the developer checks `bin/`, **Then** each binary filename clearly indicates its target OS and architecture.

---

### User Story 2 - Single Platform Build Preserved (Priority: P2)

A developer working on Linux (the primary platform) wants the existing `make build` workflow to continue working exactly as before, producing a local binary for quick iteration. The cross-platform build is an additional capability, not a replacement.

**Why this priority**: Developer experience must not regress — the default build should remain fast and simple.

**Independent Test**: Run `make build` and verify the existing behavior is unchanged.

**Acceptance Scenarios**:

1. **Given** the current Makefile target `build`, **When** the developer runs `make build`, **Then** a single binary for the current platform is produced at `bin/trino-super-cli` (same as before).
2. **Given** the cross-platform build target, **When** the developer runs it, **Then** it does not interfere with the default `build` target.

---

### User Story 3 - CI-Ready Distribution (Priority: P3)

A maintainer wants to build all platform binaries in a single command suitable for CI pipelines, with version information embedded in each binary. The artifacts are ready to upload to GitHub Releases or any distribution channel.

**Why this priority**: Enables automated releases but not required for local development.

**Independent Test**: Run the release build command and verify all binaries contain version information.

**Acceptance Scenarios**:

1. **Given** the release build target, **When** run, **Then** all platform binaries are built with version, commit hash, and build date embedded.
2. **Given** any built binary, **When** the user runs `--version`, **Then** version, commit, and build date are displayed correctly.

---

### Edge Cases

- What happens when building on Windows? The build should work on any development platform since cross-compilation handles the target OS.
- What happens if the `bin/` directory doesn't exist? It should be created automatically.
- What happens with architecture differences (e.g., arm64)? The default targets amd64, but the build system should be extensible for additional architectures.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The build system MUST produce binaries for Linux (amd64) and Windows (amd64) via a dedicated build target.
- **FR-002**: Each binary MUST have a filename that indicates its target platform (e.g., `trino-super-cli-linux-amd64`, `trino-super-cli-windows-amd64.exe`).
- **FR-003**: The existing `make build` target MUST continue to produce the current-platform binary at `bin/trino-super-cli` unchanged.
- **FR-004**: The cross-platform build target MUST embed version information (version string, git commit, build date) in each binary.
- **FR-005**: The `bin/` directory MUST be created automatically if it does not exist during any build.
- **FR-006**: All binaries MUST produce correct results when executed on their respective target operating systems.
- **FR-007**: The build system MUST support running on any development platform (cross-compilation from any OS).

### Key Entities

- **Build Target**: A named build configuration (e.g., `build`, `build-all`) that produces one or more binaries with specific OS/architecture combinations.
- **Platform Binary**: A compiled executable targeting a specific OS and architecture, with version metadata embedded, placed in the `bin/` directory.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Running a single build command produces working binaries for both Linux and Windows.
- **SC-002**: Each binary runs correctly on its target OS with all existing functionality intact (queries, actions, flags).
- **SC-003**: The default build workflow (`make build`) is unchanged — developers notice no difference in their daily workflow.
- **SC-004**: Version information is correctly embedded and displayed in all platform binaries.

## Assumptions

- The primary target architectures are amd64 for both Linux and Windows.
- The existing Go build system and Makefile are the foundation — no new build tools are introduced.
- Cross-compilation is handled by the Go toolchain's built-in cross-compilation support (GOOS/GOARCH).
- The `.exe` suffix is required for Windows binaries.
- The build runs from a Linux/macOS development machine or CI runner; cross-compilation produces Windows binaries without requiring Windows.
- arm64 and other architectures are out of scope for this feature but the build system should be extensible.
