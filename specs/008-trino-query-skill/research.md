# Research: Trino Query AI Agent Skill

**Feature**: 008-trino-query-skill
**Date**: 2026-04-17

## Research Task 1: Claude Code Agent Skill Format

**Decision**: Use the standard `.claude/skills/<skill-name>/SKILL.md` format with YAML frontmatter.

**Rationale**: This is the canonical Claude Code skill structure. Each skill lives in its own directory under `.claude/skills/` with a `SKILL.md` file containing YAML frontmatter (name, description, metadata) and a markdown body with instructions for the AI agent.

**Alternatives considered**:
- Custom plugin format — rejected because Claude Code only supports the standard SKILL.md format.
- Skills defined in CLAUDE.md — rejected because skills should be modular and independently invocable via `/skill-name`.

## Research Task 2: Binary Invocation from Skill

**Decision**: The skill will instruct the agent to invoke the binary via Bash tool using `trino-super-cli` (if on PATH) or `./bin/trino-super-cli` (relative to project root). The skill will provide both options and the agent can choose based on context.

**Rationale**: The binary is built via `make build` which produces `bin/trino-super-cli`. For development, the project-relative path works. For installed usage, the binary would be on PATH (via `make install`). The skill should document both.

**Alternatives considered**:
- Hardcode only one path — rejected because it limits flexibility.
- Require installation first — rejected because agents may work in development contexts.

## Research Task 3: Output Format for Agent Consumption

**Decision**: The skill should instruct agents to use `--format json` for all query-mode invocations and default format (table) for action-mode invocations. This matches the binary's existing defaults (JSON for queries, table for actions).

**Rationale**: JSON is the most machine-parseable format. The binary already defaults to JSON for queries and table for actions. The skill should reinforce this while explaining both formats are available.

**Alternatives considered**:
- Always JSON — rejected because table format is more readable for actions when the agent is showing results to the user.
- Always table — rejected because JSON is necessary for programmatic parsing of query results.

## Research Task 4: Error Handling Patterns for Agent Skills

**Decision**: The skill will document all error types the binary produces (connection errors, auth errors, query errors, validation errors) with their exit codes and stderr output format, so agents can detect and handle failures autonomously.

**Rationale**: Constitution Principle VI (Agent-Friendly Design) requires that command contracts be documented. The binary already uses semantic exit codes (0/1/2) and writes errors to stderr with actionable hints.

**Alternatives considered**:
- Let the agent discover errors at runtime — rejected because it wastes agent turns and user patience.
- Wrap the binary in an error-translating layer — rejected because it adds unnecessary complexity.

## Research Task 5: Row Limit Handling

**Decision**: Document the `--limit` flag with its default of 200 rows. The skill should instruct agents to use `--limit` explicitly for large result sets to avoid flooding the conversation context.

**Rationale**: The default of 200 is already set in the binary. For agent contexts, 200 rows of JSON is manageable but more could overwhelm. The skill should make agents aware of this control.

**Alternatives considered**:
- Recommend a lower default — rejected because 200 is already reasonable and the user chose it.
- Omit limit documentation — rejected because agents need to know how to control output size.
