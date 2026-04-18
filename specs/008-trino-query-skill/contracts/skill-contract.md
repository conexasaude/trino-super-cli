# Skill Contract: trino-query

**Feature**: 008-trino-query-skill
**Date**: 2026-04-17

## Interface

**Invocation**: `/trino-query <sql-or-action-description>`

**Binary**: `trino-super-cli` (on PATH or at `./bin/trino-super-cli` relative to project root)

## Input Contract

The agent receives a natural language request to query Trino or discover cluster metadata. The agent must:

1. Determine whether the request is a **query** (SQL execution) or an **action** (metadata discovery)
2. Resolve connection parameters from user input, config file, or previous context
3. Construct the appropriate binary invocation
4. Parse and present the results

## Output Contract

### Success (exit code 0)

**Query mode**: JSON array of row objects written to stdout.
```json
[{"col1": "val1", "col2": "val2"}]
```

**Action mode**: Table or JSON depending on `--format` flag. Default is table for actions.

### Usage Error (exit code 2)

Human-readable error message to stderr, including hint for resolution.
```
Error: missing required flags: --host, --user, --password
Hint: Run 'trino-super-cli --help' for usage information
```

### Runtime Error (exit code 1)

Categorized error with contextual hint:
- Connection error → verify host/port
- Auth error → verify user/password
- Query error → check SQL syntax
- Unsupported statement → only SELECT and utility statements supported

## Flag Reference

### Required (always)
- `--host STRING` — Trino server hostname
- `--user STRING` — Username
- `--password STRING` — Password

### Query mode
- `--query STRING` — SQL to execute
- `--limit INT` — Max rows (default: 200)

### Action mode
- `--action ACTION` — One of: list-catalogs, list-schemas, list-tables, describe, scrape
- `--catalog STRING` — Catalog (required for: list-schemas, list-tables, describe)
- `--schema STRING` — Schema (required for: list-tables, describe)
- `--table STRING` — Table (required for: describe)

### Optional
- `--port INT` — Port (default: 8080)
- `--ssl` — Use HTTPS
- `--insecure` — Skip TLS verification
- `--format STRING` — `json` or `table`
- `--config STRING` — Config file path

## Constraints

- `--query` and `--action` are mutually exclusive
- Only SELECT and utility statements (SHOW, DESCRIBE, EXPLAIN) are supported for `--query`
- Row limit is applied automatically unless the query already contains a LIMIT clause
