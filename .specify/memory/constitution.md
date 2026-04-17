<!--
  Sync Impact Report
  ==================
  Version change: N/A → 1.0.0 (initial ratification)
  Added principles:
    - I. Simplicity First
    - II. CLI Excellence
    - III. Code Quality
    - IV. Test-Driven Development
    - V. User Experience
    - VI. Agent-Friendly Design
  Added sections:
    - Technology Standards
    - Development Workflow
  Removed sections: N/A (initial creation)
  Templates status:
    - .specify/templates/plan-template.md ✅ no changes needed (constitution check is generic)
    - .specify/templates/spec-template.md ✅ no changes needed (requirements alignment compatible)
    - .specify/templates/tasks-template.md ✅ no changes needed (task categorization compatible)
    - .specify/templates/commands/ ✅ no changes needed (no agent-specific references)
  Follow-up TODOs: None
-->

# Trino Super CLI Constitution

## Core Principles

### I. Simplicity First

Every feature MUST be designed with the simplest viable implementation.
Complexity MUST be justified before introduction, not retroactively
explained.

- YAGNI: do not build for hypothetical future requirements.
- Prefer composition over inheritance; flat over nested; explicit
  over magic.
- If a feature requires more than a one-line install and a single
  command to run, the design is too complex.
- Every dependency MUST earn its place — avoid pulling in libraries
  for tasks the standard library handles adequately.

**Rationale**: A CLI tool lives or dies by its onboarding friction.
If users cannot install, configure, and run within minutes, they
will abandon it.

### II. CLI Excellence

Every command MUST follow Unix CLI conventions and be composable
with standard shell tooling.

- Arguments via flags and positional args; input via stdin when
  appropriate; output to stdout; errors and diagnostics to stderr.
- Provide both human-readable (table/text) and machine-readable
  (JSON) output formats.
- Every command MUST support `--help` with examples.
- Exit codes MUST be semantic: 0 = success, 1 = general error,
  2 = usage error.
- Commands MUST be idempotent where practical — running twice
  produces the same result.

**Rationale**: CLI tools are most powerful when they participate
in the shell ecosystem. Standard conventions make the tool
predictable and scriptable.

### III. Code Quality

All code MUST be clean, readable, and maintainable. No exceptions.

- Follow Go idioms and standard project layout conventions.
- Functions MUST do one thing; names MUST reveal intent.
- Error handling MUST be explicit — no silent failures, no
  swallowed errors.
- Avoid global state and hidden side effects.
- All exported symbols MUST have doc comments.
- Keep packages cohesive: high cohesion within, low coupling
  across.

**Rationale**: Code is read far more often than written. Quality
discipline prevents the compound interest of technical debt that
kills long-term velocity.

### IV. Test-Driven Development

Tests MUST be written before or alongside implementation.
Red-Green-Refactor cycle is the standard workflow.

- Every package MUST have unit tests covering public API behavior.
- Integration tests MUST verify real end-to-end command execution
  (actual binary invocation, not just function calls).
- Table-driven tests are the preferred pattern for covering
  multiple input/output scenarios.
- Test coverage MUST NOT decrease across commits.
- Test names MUST describe the scenario and expected outcome.
- Tests MUST be deterministic — no reliance on timing, external
  services, or random state without explicit mocks/fixtures.

**Rationale**: For a CLI tool, tests are the safety net that allows
confident refactoring and shipping. Integration tests catch the
real-world issues that unit tests miss.

### V. User Experience

Every interaction MUST be intuitive, forgiving, and helpful.

- Error messages MUST be actionable: state what went wrong AND
  suggest how to fix it.
- Progress feedback MUST be provided for operations exceeding
  1 second.
- Configuration MUST have sensible defaults — zero-config for
  common use cases.
- Discoverability: commands, flags, and features MUST be
  findable via `--help` and tab completion.
- Never surprise the user with destructive operations without
  confirmation.

**Rationale**: A tool that frustrates users is a tool that gets
replaced. Good UX in a CLI means respecting the user's time and
attention.

### VI. Agent-Friendly Design

All interfaces MUST be designed for both human and AI agent
consumption.

- Structured output (JSON) MUST be complete and self-describing —
  an agent MUST be able to parse results without external
  documentation.
- Commands MUST be safely executable by autonomous agents:
  no interactive prompts in non-TTY mode; support `--yes` or
  `--no-input` flags.
- Logging MUST use structured formats (key=value or JSON) so
  agents can parse and reason about diagnostic output.
- Command contracts (inputs, outputs, exit codes) MUST be
  documented and stable across minor versions.
- Prefer explicit flags over interactive wizards for agent
  invocation paths.

**Rationale**: AI agents are first-class users of this CLI.
Designing for agent consumption also improves scriptability
and automation for human users.

## Technology Standards

- **Language**: Go (latest stable version).
- **Module path**: aligned with the repository URL.
- **Dependencies**: minimize external dependencies; prefer the
  Go standard library and well-maintained, widely-adopted
  libraries only.
- **Build**: single `go build` produces a static binary with
  no runtime dependencies.
- **Cross-platform**: MUST support Linux and macOS; Windows
  support is encouraged but not blocking.
- **Distribution**: provide binaries via GitHub Releases;
  homebrew tap or similar package managers are encouraged.
- **Configuration**: use XDG-compatible config directory
  (`~/.config/trino-super-cli/`) with YAML or TOML format.

## Development Workflow

- **Branching**: feature branches follow the naming convention
  `###-feature-name` as managed by the speckit workflow.
- **Commits**: atomic commits with clear, imperative messages.
- **Review**: all changes MUST be reviewed before merge.
- **Quality gates**:
  1. All tests pass (`go test ./...`).
  2. No lint warnings (`go vet`, staticcheck, or equivalent).
  3. Go format compliant (`gofmt`).
  4. Constitution check passed.
- **Releases**: semantic versioning (MAJOR.MINOR.PATCH).
  Breaking changes require a MAJOR bump and a migration guide.

## Governance

This constitution is the authoritative source for project
principles and standards. All design decisions, code reviews,
and feature proposals MUST be evaluated against these principles.

- **Amendments**: require a documented proposal, review, and
  explicit approval. Each amendment updates the version and
  Last Amended date.
- **Conflicts**: when practices conflict with this constitution,
  the constitution takes precedence. If the constitution is
  wrong, amend it — do not ignore it.
- **Complexity exceptions**: any violation of Simplicity First
  MUST be documented in the Complexity Tracking section of
  plan.md with justification and the simpler alternative
  rejected.
- **Review cadence**: this constitution SHOULD be reviewed after
  every MAJOR version release or every 90 days, whichever
  comes first.

**Version**: 1.0.0 | **Ratified**: 2026-04-17 | **Last Amended**: 2026-04-17
