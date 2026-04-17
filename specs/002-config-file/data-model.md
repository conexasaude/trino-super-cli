# Data Model: Trino Config File

**Feature**: 002-config-file
**Date**: 2026-04-17

## Entities

### ConfigFile

A parsed key=value properties file containing Trino connection settings.

| Field | Type | Description |
|-------|------|-------------|
| Path | string | Resolved file path (default or --config) |
| Properties | map[string]string | Parsed key=value pairs |

**Valid property keys**: host, port, ssl, insecure, catalog, schema, user,
password, format

**Invalid property key**: query (rejected with warning)

### ParseError

Error detail for a malformed config file line.

| Field | Type | Description |
|-------|------|-------------|
| Path | string | Config file path |
| Line | int | 1-based line number |
| Content | string | Raw line content |
| Message | string | Description of the problem |

## Entity Relationships

```text
Config (existing, from flags)
  │
  ├── reads ──► ConfigFile (new)
  │                │
  │                └── parsed from ──► key=value file
  │
  └── merges ──► Config (final, with precedence: flags > file > defaults)
```

## State Transitions

### Config Resolution Flow

```text
[Parse CLI Flags]
       │
       ├── Track explicitly-set flags
       │
       ▼
[Determine Config Path]
       │
       ├── --config flag provided? → Use that path
       ├── Default path exists?    → Use ~/.config/trino-super-cli/config.properties
       └── Neither?                → Skip file loading
       │
       ▼
[Parse Config File]
       │
       ├── Malformed line? → Error (exit 1)
       ├── Unknown key?    → Warning to stderr, continue
       └── Success         → map[string]string
       │
       ▼
[Merge: Apply file values for unset flags]
       │
       ├── CLI flag explicitly set → Keep flag value
       ├── CLI flag at default     → Apply file value (if present)
       └── Neither flag nor file   → Keep built-in default
       │
       ▼
[Validate merged Config]
       │
       └── Continue with existing validation logic
```
