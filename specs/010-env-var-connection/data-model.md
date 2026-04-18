# Data Model: Environment Variable Connection Configuration

**Branch**: `010-env-var-connection` | **Date**: 2026-04-17

## Entities

### Environment Variable Mapping

Maps TRINO_* environment variable names to Config struct fields.

| Env Variable | Config Field | Type | Required | Default | Validation |
|-------------|-------------|------|----------|---------|------------|
| TRINO_HOST | Host | string | Yes | (none) | Non-empty string |
| TRINO_USER | User | string | Yes | (none) | Non-empty string |
| TRINO_PASSWORD | Password | string | Yes | (none) | Non-empty string |
| TRINO_PORT | Port | int | No | 8080 | Valid integer |
| TRINO_SSL | SSL | bool | No | false | "true" or "false" (strconv.ParseBool) |
| TRINO_INSECURE | Insecure | bool | No | false | "true" or "false" (strconv.ParseBool) |
| TRINO_CATALOG | Catalog | string | No | (empty) | Non-empty string when provided |
| TRINO_SCHEMA | Schema | string | No | (empty) | Non-empty string when provided |
| TRINO_FORMAT | Format | string | No | "json" | "json" or "table" |

### Config Variable Resolution

Process for expanding `${VAR}` references in config.properties values.

| Input | Condition | Output |
|-------|-----------|--------|
| `host=${TRINO_HOST}` | TRINO_HOST=trino.example.com | `host=trino.example.com` |
| `host=${TRINO_HOST}` | TRINO_HOST unset | `host=` (empty, treated as unset) |
| `host=${TRINO_HOST}` | TRINO_HOST="" | `host=` (empty, treated as unset) |
| `host=literal-value` | N/A | `host=literal-value` (unchanged) |
| `host=${UNSET_VAR}` | UNSET_VAR not in env | `host=` (empty, treated as unset) |

## Precedence Resolution

Order of application (each step only fills fields not yet set):

1. **CLI flags** — Set by user via `--host`, `--user`, etc. Tracked by `flagsSet`.
2. **Environment variables** — Read via `os.Getenv("TRINO_*")`. Applied only for unset fields.
3. **Config file values** — Parsed from config.properties (with `${VAR}` expansion). Applied only for still-unset fields.
4. **Built-in defaults** — Hard-coded defaults (e.g., port=8080, format="json").

### Conflict Resolution Examples

| Scenario | Host Source | User Source | Password Source |
|----------|------------|-------------|-----------------|
| `--host X` + TRINO_HOST=Y + file host=Z | --host (X) | TRINO_HOST (Y) | file (Z) |
| TRINO_HOST=X + file host=Y | TRINO_HOST (X) | — | — |
| `--host X` + TRINO_HOST=Y | --host (X) | — | — |
| file host=X only | file (X) | — | — |

## Validation Rules

All validation rules apply uniformly regardless of source (env var, config file, or flag):

- **Port**: Must be a valid integer (strconv.Atoi)
- **SSL**: Must be parseable as boolean (strconv.ParseBool)
- **Insecure**: Must be parseable as boolean (strconv.ParseBool)
- **Format**: Must be "json" or "table"
- **Required fields**: Host, User, Password must be non-empty after all sources merged
