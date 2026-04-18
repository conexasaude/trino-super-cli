# Data Model: Trino Query AI Agent Skill

**Feature**: 008-trino-query-skill
**Date**: 2026-04-17

## Entities

### Skill Definition

The primary artifact — a single SKILL.md file.

| Field | Type | Description |
|-------|------|-------------|
| name | string | `trino-query` — the slash-command name for invocation |
| description | string | Short description shown in skill listings |
| body | markdown | Full instructions for the AI agent |

### Connection Parameters

Parameters the agent passes to the binary to connect to a Trino cluster.

| Parameter | Flag | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| Host | `--host` | Yes | - | Trino server hostname |
| Port | `--port` | No | 8080 | Trino server port |
| User | `--user` | Yes | - | Username for authentication |
| Password | `--password` | Yes | - | Password for authentication |
| SSL | `--ssl` | No | false | Use HTTPS connection |
| Insecure | `--insecure` | No | false | Skip TLS certificate verification |
| Catalog | `--catalog` | Conditional | - | Session catalog (required for some actions) |
| Schema | `--schema` | Conditional | - | Session schema (required for some actions) |
| Config | `--config` | No | `~/.config/trino-super-cli/config.properties` | Config file path |

### Query Parameters

Parameters for query execution mode.

| Parameter | Flag | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| Query | `--query` | Yes (or stdin) | - | SQL query to execute |
| Format | `--format` | No | json (query) / table (action) | Output format |
| Limit | `--limit` | No | 200 | Max rows returned |

### Action Parameters

Parameters for metadata discovery mode.

| Action | Required Flags | Output |
|--------|---------------|--------|
| list-catalogs | host, user, password | List of catalog names |
| list-schemas | + catalog | List of schema names |
| list-tables | + schema | Table name, type (TABLE/VIEW), comment |
| describe | + table | Column name, type, comment |
| scrape | host, user, password | Full cluster inventory |

### Query Result (JSON)

```json
[
  {"column_name": "value", "other_column": "value"},
  ...
]
```

Array of objects where keys are column names from the SQL result.

### Action Result (JSON)

Same structure — array of objects with column names as keys. For action mode, columns are normalized:
- list-tables: `Name`, `Type`, `Comment`
- describe: `Name`, `Type`, `Comment`

### Error Result

Written to stderr (not stdout). Exit code indicates category:
- **Exit 2**: Usage/validation error (missing flags, invalid action)
- **Exit 1**: Runtime error (connection failure, auth failure, query error)
