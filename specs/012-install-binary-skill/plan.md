# Implementation Plan: Binary Install Skill

**Branch**: `012-install-binary-skill` | **Date**: 2026-04-20 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/012-install-binary-skill/spec.md`

## Summary

Create a new `install-binary` Claude Code skill that builds the `trino-super-cli` binary from source and installs it locally or globally. Update the existing `trino-query` skill to automatically check for and trigger binary installation when the binary is missing, ensuring a seamless zero-setup experience.

## Technical Context

**Language/Version**: N/A — Claude Code skill artifacts (SKILL.md files with YAML frontmatter)
**Primary Dependencies**: Claude Code skill framework, existing Makefile targets (`make build`, `make install`)
**Storage**: N/A
**Testing**: Manual verification (invoke skills in Claude Code session)
**Target Platform**: Claude Code CLI (Linux, macOS, Windows)
**Project Type**: Claude Code skill (documentation/configuration artifact)
**Performance Goals**: Binary build under 30 seconds; availability check under 1 second
**Constraints**: Skill must work within Claude Code's skill invocation and instruction framework
**Scale/Scope**: 1 new skill file to create, 1 existing skill file to modify

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | Install skill is a thin wrapper around existing `make build`/`make install`. No new abstractions. |
| II. CLI Excellence | PASS | Skill leverages existing binary's CLI conventions. No new CLI commands introduced. |
| III. Code Quality | PASS | Deliverables are SKILL.md documentation files. Clear, well-structured content. |
| IV. Test-Driven Development | DEFERRED | Feature is a documentation/configuration artifact, not Go code. Manual verification applies. |
| V. User Experience | PASS | Auto-install ensures zero-setup UX. Error messages guide users to fix prerequisites. |
| VI. Agent-Friendly Design | PASS | Skills are designed for agent consumption. Structured output from build commands. |

**Gate Result**: PASS — No violations. TDD deferred as appropriate for documentation artifacts.

## Project Structure

### Documentation (this feature)

```text
specs/012-install-binary-skill/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
skills/
├── trino-query/
│   └── SKILL.md         # MODIFY: add binary availability check + auto-install trigger
└── install-binary/
    └── SKILL.md         # CREATE: new install-binary skill
```

**Structure Decision**: Single project. The feature creates one new skill directory (`skills/install-binary/`) and modifies one existing skill file (`skills/trino-query/SKILL.md`). No Go source code changes — this is purely a Claude Code skill artifact.

## Complexity Tracking

No violations to justify. All principles satisfied or appropriately deferred.
