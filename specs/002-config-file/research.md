# Research: Trino Config File

**Feature**: 002-config-file
**Date**: 2026-04-17

## Decision: Config File Format

**Decision**: Use key=value (Java properties) format.

**Rationale**:
- User explicitly requested "config property file".
- Principle I (Simplicity First): key=value can be parsed with Go stdlib
  (bufio.Scanner, strings.SplitN). No external dependencies.
- Human-readable, well-understood, and easy to generate/validate.
- No YAML/TOML library needed — both would require external deps
  (gopkg.in/yaml.v3 or github.com/BurntSushi/tomy).

**Alternatives considered**:
- **YAML**: More expressive (nested structures, lists) but overkill for flat
  key-value pairs. Requires gopkg.in/yaml.v3.
- **TOML**: Good for config files but requires github.com/BurntSushi/toml.
- **JSON**: Machines write it well, humans not so much. No comments support.
  Technically stdlib-parseable but poor UX for hand-edited config.

## Decision: Config File Location

**Decision**: Default to `~/.config/trino-super-cli/config.properties`
(XDG-compliant). Override via `--config` flag.

**Rationale**:
- Constitution Technology Standards specify XDG-compatible config directory.
- `~/.config/` is the XDG Base Directory standard on Linux and macOS.
- `--config` flag allows project-specific or environment-specific overrides.

**Alternatives considered**:
- `~/.trino-super-cli/config.properties`: Dot-directory in home (spec's
  original suggestion). Simpler but doesn't follow XDG convention.
- `./.trino-config`: Project-local file. Useful but could conflict with
  per-project configs. Can be achieved via `--config ./.trino-config`.

## Decision: Precedence Rules

**Decision**: CLI flags > config file > built-in defaults.

**Rationale**:
- Standard convention for CLI tools (git, ssh, curl all follow this pattern).
- `flag.Parse` sets defaults, then we overlay file values for unset fields,
  then CLI flags naturally take precedence because they override the
  file-applied defaults.
- Implementation: after parsing flags, track which flags were explicitly set
  vs. left at defaults. Only apply config file values for fields left at
  defaults.

**Implementation strategy**: Use a `flagsSet` map to track which flags the
user explicitly provided. After parsing flags, read the config file and apply
its values only for flags NOT in the `flagsSet` map.

## Decision: Parser Implementation

**Decision**: Line-by-line bufio.Scanner parser in internal/configfile/.

**Rationale**:
- ~50 lines of parsing code, handles comments (#), blank lines, empty values.
- Separate package for testability and separation of concerns.
- Returns structured data (map[string]string) for the config package to merge.

**Error handling**:
- Malformed lines (no `=`): error with file path and line number.
- Unknown keys: warning to stderr, continue processing.
- Empty values (`key=`): treated as unset (skip).
- Unreadable file: error with actionable message.
- Missing default file: silent, proceed with flags only.
