---
name: trino-query
description: Query Trino clusters and discover metadata using the trino-super-cli binary. Supports SQL query execution with JSON output and cluster discovery actions (list-catalogs, list-schemas, list-tables, describe, scrape).
metadata:
  author: trino-super-cli
  source: skills/trino-query/SKILL.md
  user-invocable: true
---

# Trino Query Skill

Execute SQL queries and discover metadata on Trino clusters using the `trino-super-cli` binary.

## Binary Setup (Automatic)

**Before executing any query or action**, you MUST ensure the `trino-super-cli` binary is available. Follow these steps in order:

### Step 1: Check for the binary

```bash
test -f ./bin/trino-super-cli && echo "FOUND_LOCAL" || echo "NOT_FOUND_LOCAL"
which trino-super-cli 2>/dev/null && echo "FOUND_PATH" || echo "NOT_FOUND_PATH"
```

### Step 2: Determine binary path

- If `FOUND_LOCAL`: use `./bin/trino-super-cli`
- If `FOUND_PATH` only: use `trino-super-cli` (the PATH-installed version)
- If neither found: proceed to Step 3

### Step 3: Build the binary (only if not found)

1. **Check Go is installed**:
   ```bash
   go version
   ```
   If this fails, report the error to the user:
   > Go is required to build trino-super-cli. Install Go 1.25.0+ from https://go.dev/dl/

2. **Build from source**:
   ```bash
   make build
   ```
   This produces `./bin/trino-super-cli` for the current platform.

3. **Verify the build**:
   ```bash
   ./bin/trino-super-cli --version
   ```
   If the build fails, report the full error output to the user and stop. Do not attempt to execute queries.

### Step 4: Use the resolved binary path

Use `./bin/trino-super-cli` (preferred) or `trino-super-cli` (PATH) for all subsequent commands in this skill.

---

## Configuration (Optional)

### Config file

Create `~/.config/trino-super-cli/config.properties` for default connection settings:
```properties
host=trino.example.com
port=8080
user=admin
password=secret
ssl=true
```

### Environment variables

Alternative to flags and config file:
```bash
export TRINO_HOST=trino.example.com
export TRINO_USER=admin
export TRINO_PASSWORD=secret
```
See [Environment Variables](#environment-variables) for the full list.

---

## Query Mode

Execute a SQL query against a Trino cluster. Results are returned as a JSON array on stdout.

### Basic Query

```bash
trino-super-cli --host HOST --user USER --password PASS --query "SELECT * FROM catalog.schema.table LIMIT 10"
```

### Output Format

Query mode defaults to JSON output. Each row is an object with column names as keys:

```json
[
  {"id": 1, "name": "Alice"},
  {"id": 2, "name": "Bob"}
]
```

Use `--format table` for human-readable tabular output:

```bash
trino-super-cli --host HOST --user USER --password PASS --query "SELECT 1" --format table
```

### Row Limit

By default, queries are limited to **200 rows**. The limit is appended automatically unless the query already contains a `LIMIT` clause.

Override with `--limit`:

```bash
trino-super-cli --host HOST --user USER --password PASS --query "SELECT * FROM large_table" --limit 50
```

Disable the limit entirely with `--limit 0`.

### Stdin Pipe

Pipe a query via stdin when `--query` is not provided:

```bash
echo "SELECT COUNT(*) FROM hive.default.orders" | trino-super-cli --host HOST --user USER --password PASS
```

---

## Query Result Format

Query results are always a JSON array on stdout:

```json
[
  {"column_name_1": "value1", "column_name_2": "value2"},
  {"column_name_1": "value3", "column_name_2": "value4"}
]
```

- Empty result sets return `[]`.
- Column names match the SQL result exactly (case-sensitive).
- Null values appear as `null` in JSON.

---

## Action Mode

Discover cluster metadata without writing SQL. Use the `--action` flag with one of five actions.

### list-catalogs

List all available catalogs in the cluster.

```bash
trino-super-cli --host HOST --user USER --password PASS --action list-catalogs --format json
```

Output: Array of objects with a `Catalog` column.

### list-schemas

List all schemas in a catalog. Requires `--catalog`.

```bash
trino-super-cli --host HOST --user USER --password PASS --action list-schemas --catalog hive --format json
```

Output: Array of objects with a `Schema` column.

### list-tables

List all tables and views in a schema. Requires `--catalog` and `--schema`.

```bash
trino-super-cli --host HOST --user USER --password PASS --action list-tables --catalog hive --schema default --format json
```

Output: Array of objects with normalized columns: `Name`, `Type` (TABLE or VIEW), `Comment`.

### describe

Show column details for a table. Requires `--catalog`, `--schema`, and `--table`.

```bash
trino-super-cli --host HOST --user USER --password PASS --action describe --catalog hive --schema default --table users --format json
```

Output: Array of objects with normalized columns: `Name`, `Type`, `Comment`.

### scrape

Full cluster inventory — all catalogs, schemas, tables, and columns.

```bash
trino-super-cli --host HOST --user USER --password PASS --action scrape --format json
```

Output: Nested JSON structure with the complete cluster inventory. Warnings (e.g., inaccessible schemas) are printed to stderr.

### Action Output Formats

Actions default to `--format table` (human-readable). Use `--format json` for machine-parseable output. When using JSON, column names are normalized:

| Action     | Normalized Columns           |
|------------|------------------------------|
| list-tables | `Name`, `Type`, `Comment`   |
| describe   | `Name`, `Type`, `Comment`    |

---

## Flag Reference

### Required Flags (always needed)

| Flag           | Description                  |
|----------------|------------------------------|
| `--host STRING`  | Trino server hostname       |
| `--user STRING`  | Username for authentication |
| `--password STRING` | Password for authentication |

### Query Flags

| Flag            | Default | Description                        |
|-----------------|---------|------------------------------------|
| `--query STRING`  | —       | SQL query to execute               |
| `--limit INT`     | 200     | Maximum rows returned by --query   |
| `--format STRING` | json    | Output format: `json` or `table`   |

### Action Flags

| Flag              | Description                                                        |
|-------------------|--------------------------------------------------------------------|
| `--action ACTION`   | Action to execute: `list-catalogs`, `list-schemas`, `list-tables`, `describe`, `scrape` |
| `--catalog STRING`  | Catalog name (required for: list-schemas, list-tables, describe)  |
| `--schema STRING`   | Schema name (required for: list-tables, describe)                  |
| `--table STRING`    | Table name (required for: describe)                                 |

### Optional Flags

| Flag              | Default | Description                              |
|-------------------|---------|------------------------------------------|
| `--port INT`        | 8080    | Trino server port                        |
| `--ssl`             | false   | Use HTTPS connection                     |
| `--insecure`        | false   | Skip TLS certificate verification        |
| `--format STRING`   | —       | Output format: `json` or `table`         |
| `--config STRING`   | —       | Path to config properties file           |

### Constraints

- `--query` and `--action` are mutually exclusive.
- Only SELECT and utility statements (SHOW, DESCRIBE, EXPLAIN) are supported for `--query`.
- `--limit` has no effect when the query already contains a `LIMIT` clause.

---

## Config File

Connection settings can be stored in a config file to avoid passing flags every time.

**Default path**: `~/.config/trino-super-cli/config.properties`

**Format**: Key-value properties file (one per line, `#` comments, blank lines ignored).

**Supported keys**: `host`, `port`, `ssl`, `insecure`, `catalog`, `schema`, `user`, `password`, `format`

**Variable expansion**: Use `${ENV_VAR}` in values to reference environment variables:

```properties
host=${TRINO_HOST}
user=${TRINO_USER}
password=${TRINO_PASSWORD}
```

**Precedence**: CLI flags > environment variables > config file values > built-in defaults

Example:
```properties
# Trino connection
host=trino.prod.example.com
port=8443
ssl=true
insecure=false
user=service_account
password=vault:trino-service-key
format=json
```

---

## Environment Variables

Connection parameters can be set via `TRINO_*` environment variables, eliminating the need for flags or a config file.

| Variable | Description | Default |
|----------|-------------|---------|
| `TRINO_HOST` | Trino server hostname | |
| `TRINO_USER` | Username for authentication | |
| `TRINO_PASSWORD` | Password for authentication | |
| `TRINO_PORT` | Trino server port | `8080` |
| `TRINO_SSL` | Use HTTPS (`true`/`false`) | `false` |
| `TRINO_INSECURE` | Skip TLS verification (`true`/`false`) | `false` |
| `TRINO_CATALOG` | Session catalog | |
| `TRINO_SCHEMA` | Session schema | |
| `TRINO_FORMAT` | Output format (`table`/`json`) | `json` |

Empty environment variables are treated as unset.

---

## Error Handling

The binary uses semantic exit codes and writes all errors to stderr.

### Exit Codes

| Exit Code | Category            | Meaning                              |
|-----------|---------------------|--------------------------------------|
| 0         | Success             | Query or action completed normally   |
| 1         | Runtime error       | Connection, auth, or query failure   |
| 2         | Usage error         | Invalid flags or missing parameters  |

### Error Categories

**Connection error** (exit 1):
```
Error: connection refused
Hint: Verify --host and --port, and that Trino is running
```

**Authentication error** (exit 1):
```
Error: authentication failed
Hint: Verify --user and --password are correct
```

**Query error** (exit 1):
```
Error: line 1:15: mismatched input 'SELEC'
```

**Unsupported statement** (exit 1):
```
Error: unsupported statement type: INSERT
Hint: Only SELECT and utility statements (SHOW, DESCRIBE, EXPLAIN) are supported
```

**Validation error** (exit 2):
```
Error: action "list-tables" requires --catalog flag
```

```
Error: missing required configuration: --host (or TRINO_HOST), --user (or TRINO_USER), --password (or TRINO_PASSWORD)
Hint: Run 'trino-super-cli --help' for usage information
```

---

## Examples

### Basic query
```bash
trino-super-cli --host trino.example.com --user admin --password secret \
  --query "SELECT * FROM hive.default.users LIMIT 10"
```

### Query with custom limit
```bash
trino-super-cli --host trino.example.com --user admin --password secret \
  --query "SELECT * FROM hive.default.orders" --limit 50
```

### List all catalogs
```bash
trino-super-cli --host trino.example.com --user admin --password secret \
  --action list-catalogs --format json
```

### List tables in a schema
```bash
trino-super-cli --host trino.example.com --user admin --password secret \
  --action list-tables --catalog hive --schema default --format json
```

### Describe a table
```bash
trino-super-cli --host trino.example.com --user admin --password secret \
  --action describe --catalog hive --schema default --table users --format json
```

### Full cluster inventory
```bash
trino-super-cli --host trino.example.com --user admin --password secret \
  --action scrape --format json
```

### SSL connection with custom port
```bash
trino-super-cli --host trino.example.com --port 8443 --user admin --password secret \
  --ssl --insecure --query "SELECT 1"
```

### Using config file (no flags needed for connection)
```bash
trino-super-cli --query "SELECT COUNT(*) FROM hive.default.orders"
```

### Using environment variables (no flags needed)
```bash
export TRINO_HOST=trino.example.com TRINO_USER=admin TRINO_PASSWORD=secret
trino-super-cli --query "SELECT 1"
```

### Config file with variable expansion
```properties
# Shared template — credentials come from environment
host=${TRINO_HOST}
user=${TRINO_USER}
password=${TRINO_PASSWORD}
port=8080
ssl=true
```
