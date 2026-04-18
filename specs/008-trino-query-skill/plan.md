# Implementation Plan: Trino Query AI Agent Skill

**Branch**: `008-trino-query-skill` | **Date**: 2026-04-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/008-trino-query-skill/spec.md`

## Summary

Create a Claude Code Agent Skill (`trino-query`) that wraps the pre-built `trino-super-cli` binary, enabling AI agents to execute SQL queries and discover cluster metadata against Trino clusters. The skill is a single `SKILL.md` file in `.claude/skills/trino-query/` with comprehensive documentation of all binary flags, actions, and output formats so agents can autonomously construct valid invocations.

## Technical Context

**Language/Version**: Go 1.25.0 (existing binary, no code changes needed)
**Primary Dependencies**: None (skill is a documentation/configuration artifact)
**Storage**: N/A
**Testing**: Manual invocation through Claude Code agent; existing binary tests unchanged
**Target Platform**: Linux, macOS (matches binary support)
**Project Type**: Claude Code Agent Skill (SKILL.md markdown file)
**Performance Goals**: N/A (delegated to binary)
**Constraints**: Skill must be self-describing enough for an agent to use without external docs
**Scale/Scope**: Single skill file covering all binary flags and actions

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | Single SKILL.md file, no code changes, no new dependencies |
| II. CLI Excellence | PASS | Skill wraps existing CLI with all its flags and conventions |
| III. Code Quality | PASS | No code changes; skill documentation must be clear and accurate |
| IV. Test-Driven Development | PASS | Skill is a config artifact; existing binary tests cover functionality |
| V. User Experience | PASS | Skill provides examples, error guidance, and all flag documentation |
| VI. Agent-Friendly Design | PASS | Core purpose of this feature — designed specifically for agent consumption |

**Result**: All gates PASS. No violations to justify.

## Project Structure

### Documentation (this feature)

```text
specs/008-trino-query-skill/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   └── skill-contract.md
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
.claude/skills/
└── trino-query/
    └── SKILL.md         # The agent skill definition
```

**Structure Decision**: Single skill directory with one SKILL.md file. No code changes to the Go binary. The skill is purely a documentation/configuration artifact that tells AI agents how to invoke the existing binary.

## Complexity Tracking

> No violations — section intentionally empty.
