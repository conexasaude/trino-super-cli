# CLI Contract: trino-super-cli

**Feature**: 001-trino-cli-connect
**Date**: 2026-04-17

## Command

```
trino-super-cli [flags]
```

Single-command tool. No subcommands in v1.

## Flags

### Required Flags

| Flag | Type | Description |
|------|------|-------------|
| `--host` | string | Trino server hostname |
| `--user` | string | Username for authentication |
| `--password` | string | Password for authentication |

### Conditional Flags

| Flag | Type | Description |
|------|------|-------------|
| `--query` | string | SQL query to execute (mutually exclusive with stdin) |

Either `--query` or stdin MUST be provided. If both are provided, exit
with code 2. If neither is provided, exit with code 2.

### Optional Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--port` | int | 8080 | Trino server port |
| `--ssl` | bool | false | Use HTTPS connection |
| `--insecure` | bool | false | Skip TLS certificate verification |
| `--catalog` | string | "" | Set session catalog |
| `--schema` | string | "" | Set session schema |
| `--format` | string | "json" | Output format (only "json" in v1) |

### Meta Flags

| Flag | Description |
|------|-------------|
| `--help` | Display help text with all flags and examples |
| `--version` | Display version, git commit, and build date |

## Input Sources

### Query from flag
```
trino-super-cli --host trino.example.com --user admin --password secret \
  --query "SELECT * FROM hive.default.my_table LIMIT 10"
```

### Query from stdin
```
echo "SELECT * FROM hive.default.my_table LIMIT 10" | \
  trino-super-cli --host trino.example.com --user admin --password secret
```

### Query from file
```
cat query.sql | trino-super-cli --host trino.example.com --user admin --password secret
```

## Output Contract

### stdout (success)

Valid JSON array of row objects:
```json
[{"name": "Alice", "age": 30}, {"name": "Bob", "age": 25}]
```

- Empty result set: `[]`
- One JSON value terminated by newline
- No trailing comma
- No BOM or other prefix

### stderr (all diagnostics)

All errors, warnings, and diagnostic messages go to stderr:

```
Error: Authentication failed: Access Denied (HTTP 401)
Hint: Verify --user and --password are correct
```

```
Error: Connection refused: trino.example.com:8080
Hint: Verify --host and --port, and that Trino is running
```

```
Error: Unsupported statement type: INSERT
Hint: Only SELECT and utility statements (SHOW, DESCRIBE, EXPLAIN) are supported
```

### stderr (help)

```
Usage: trino-super-cli [flags]

Connect to a Trino cluster and execute SQL queries.

Required Flags:
  --host STRING      Trino server hostname
  --user STRING      Username for authentication
  --password STRING  Password for authentication
  --query STRING     SQL query to execute (or use stdin)

Optional Flags:
  --port INT         Trino server port (default: 8080)
  --ssl              Use HTTPS connection (default: false)
  --insecure         Skip TLS certificate verification (default: false)
  --catalog STRING   Set session catalog
  --schema STRING    Set session schema
  --format STRING    Output format: json (default: "json")

Meta Flags:
  --help             Show this help message
  --version          Show version information

Examples:
  # Basic query
  trino-super-cli --host localhost --user admin --password secret \
    --query "SELECT 1"

  # Query with SSL and catalog
  trino-super-cli --host trino.example.com --port 443 --ssl \
    --user admin --password secret --catalog hive --schema default \
    --query "SHOW TABLES"

  # Query from stdin (pipe)
  echo "SELECT * FROM hive.default.users LIMIT 10" | \
    trino-super-cli --host localhost --user admin --password secret

  # Query from file
  cat query.sql | trino-super-cli --host localhost --user admin --password secret
```

## Exit Codes

| Code | Meaning | stderr |
|------|---------|--------|
| 0 | Success | Silent (unless --verbose) |
| 1 | Runtime error | Error message with hint |
| 2 | Usage error | Usage summary with missing flags |

## Agent Integration Notes

- No interactive prompts — fully non-interactive
- JSON output is parseable without external documentation
- Exit codes are machine-checkable
- `--query` flag enables programmatic invocation
- stdin support enables file-based and pipe-based workflows
- `--format json` is the default and only format in v1
