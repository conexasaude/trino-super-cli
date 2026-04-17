# Research: Project README

## Decision: README structure follows standard open-source Go CLI conventions

**Rationale**: The README should follow the widely-adopted structure for Go CLI tools on GitHub: title + description, installation, quick start, usage reference, configuration, development. This is what users expect and what renders well on GitHub.

**Alternatives considered**:
- Minimal README (just description + install): rejected — users need command reference
- Wiki-based docs: rejected — README is the GitHub landing page, most users won't navigate further
- Manpage-style: rejected — too formal for a README; --help already serves this purpose

## Decision: Examples use real flag names from --help output

**Rationale**: The README examples must match the actual CLI interface exactly. All flag names and action values come from the existing `printHelp()` in main.go.

**Alternatives considered**:
- Invented examples: rejected — would be misleading
- Link to --help output: rejected — README should be self-contained

## Decision: Config file section documents key=value format

**Rationale**: The existing config file format (from feature 002) is Java-style properties (key=value, # comments). The README must document this format, the default path (~/.config/trino-super-cli/config.properties), and flag precedence rules.

**Alternatives considered**:
- TOML/YAML format suggestion: rejected — doesn't match actual implementation
