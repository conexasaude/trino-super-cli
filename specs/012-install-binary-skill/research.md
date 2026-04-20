# Research: Binary Install Skill

**Branch**: `012-install-binary-skill` | **Date**: 2026-04-20

## Decision 1: Skill File Location

**Decision**: Place `install-binary` skill in `skills/install-binary/SKILL.md`

**Rationale**: Follows the existing convention where `trino-query` lives in `skills/trino-query/SKILL.md`. Keeping skills in the `skills/` directory (not `.claude/skills/`) is the established pattern for this project. The `.claude/skills/` directory is reserved for speckit workflow skills.

**Alternatives considered**:
- `.claude/skills/install-binary/` — would mix project skills with speckit workflow skills
- Root-level `SKILL.md` — no separation of concerns; project has multiple skills

## Decision 2: Binary Detection Approach

**Decision**: Check `./bin/trino-super-cli` first (file exists check), then `trino-super-cli` on PATH (via `which` command). If neither found, trigger auto-install.

**Rationale**: Matches the existing binary resolution logic documented in the trino-query skill. The local binary takes precedence over the PATH-installed one, which aligns with development workflow (build locally, use latest code).

**Alternatives considered**:
- Only check PATH — would miss the common case of a locally-built binary
- Only check `./bin/` — would fail for users who did `make install` globally
- Version-based freshness check — over-engineered for a skill; rebuild is explicit

## Decision 3: Auto-Install Integration Pattern in trino-query

**Decision**: Add a "Binary Setup" section at the top of the trino-query skill that instructs Claude to check for the binary and, if missing, build it using `make build` directly. The section includes clear steps: check paths, build if needed, verify success.

**Rationale**: Claude Code skills are instruction documents — they guide the AI agent's behavior. Rather than invoking a separate skill via complex cross-skill calls, embedding the build instructions directly in a setup section of trino-query is simpler and more reliable. The dedicated `install-binary` skill still exists for explicit standalone use.

**Alternatives considered**:
- Cross-skill invocation (trino-query calls install-binary) — Claude Code doesn't have a formal skill-to-skill call mechanism; embedding instructions is more reliable
- Pre-check script — adds a Go code dependency for what is essentially a documentation concern
- Wrapper script — unnecessary indirection; the skill itself can describe the check logic

## Decision 4: Global Install Handling

**Decision**: The dedicated `install-binary` skill supports a `--global` flag description in its instructions. When global mode is requested, Claude runs `make install` which copies to `/usr/local/bin/`. If permissions fail, the skill instructs Claude to suggest `sudo make install` or falling back to local.

**Rationale**: The Makefile already has `make install` with the correct target. Leveraging it keeps the skill simple. Permission handling follows the Unix convention of suggesting `sudo`.

**Alternatives considered**:
- Custom install path via argument — adds complexity; `/usr/local/bin/` is the standard location
- Detect permissions upfront — unnecessary; the error from `make install` is self-explanatory

## Decision 5: Platform Detection

**Decision**: Use `make build` (current platform) by default. The skill documents that `make build-linux`, `make build-windows`, and `make build-all` are available for explicit cross-compilation when needed.

**Rationale**: `make build` already builds for the current platform using `go build`. Cross-compilation is an explicit opt-in via the skill's instructions, matching the Makefile's design. For auto-install from trino-query, always use `make build` (current platform).

**Alternatives considered**:
- Auto-detect and cross-compile — over-engineered; users who need cross-compilation know their target
- Only support current platform — too restrictive; document the options instead
