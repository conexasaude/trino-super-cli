# trino-super-cli

A CLI tool for querying and exploring Trino clusters.

## Installation

Requires Go 1.22 or later.

```bash
go build -o trino-super-cli .
```

Verify the installation:

```bash
./trino-super-cli --version
```

## Quick Start

Connect to a Trino cluster and run a query:

```bash
./trino-super-cli --host localhost --user admin --password secret \
  --query "SELECT 1"
```

Or use an action to explore the cluster without writing SQL:

```bash
./trino-super-cli --host localhost --user admin --password secret \
  --action list-catalogs
```

Output (table format, default for actions):

```text
Catalog
-------
hive
system
```

Switch to JSON with `--format json`:

```bash
./trino-super-cli --host localhost --user admin --password secret \
  --action list-catalogs --format json
```

Output:

```json
[
  {
    "Catalog": "hive"
  },
  {
    "Catalog": "system"
  }
]
```

## Usage

### Flags

| Flag | Description | Default |
|------|-------------|---------|
| **Required** | | |
| `--host` | Trino server hostname | |
| `--user` | Username for authentication | |
| `--password` | Password for authentication | |
| **Query** | | |
| `--query` | SQL query to execute (or pipe via stdin) | |
| **Action** | | |
| `--action` | Discovery action to execute | |
| `--catalog` | Catalog name (required for some actions) | |
| `--schema` | Schema name (required for some actions) | |
| `--table` | Table name (required for describe) | |
| **Optional** | | |
| `--port` | Trino server port | `8080` |
| `--ssl` | Use HTTPS connection | `false` |
| `--insecure` | Skip TLS certificate verification | `false` |
| `--format` | Output format: `table` or `json` | `table` (actions) / `json` (query) |
| **Meta** | | |
| `--help` | Show help message | |
| `--version` | Show version information | |

`--query` and `--action` are mutually exclusive.

## Actions

### list-catalogs

List all catalogs in the cluster.

```bash
trino-super-cli --action list-catalogs
```

### list-schemas

List all schemas in a catalog. Requires `--catalog`.

```bash
trino-super-cli --action list-schemas --catalog hive
```

### list-tables

List all tables and views in a schema. Requires `--catalog` and `--schema`. Output includes a `Type` column showing `TABLE` or `VIEW`.

```bash
trino-super-cli --action list-tables --catalog hive --schema default
```

### describe

Show column names and types for a table. Requires `--catalog`, `--schema`, and `--table`.

```bash
trino-super-cli --action describe --catalog hive --schema default --table users
```

### scrape

Full cluster inventory including catalogs, schemas, tables, views, and columns. Runs sequentially and continues on errors (warnings printed to stderr).

```bash
trino-super-cli --action scrape
```

Output (table format):

```text
hive
  default
    users (BASE TABLE)
      id: integer
      name: varchar
    orders (BASE TABLE)
      id: integer
      amount: decimal(10,2)
  raw
    events (BASE TABLE)
      data: varchar
```

## Configuration

Create a config file or set environment variables to avoid repeating flags on every command.

### Environment Variables

Set `TRINO_*` environment variables for connection parameters:

```bash
export TRINO_HOST=trino.example.com
export TRINO_USER=admin
export TRINO_PASSWORD=secret

# Optional
export TRINO_PORT=8080
export TRINO_SSL=true
export TRINO_INSECURE=false
export TRINO_CATALOG=hive
export TRINO_SCHEMA=default
export TRINO_FORMAT=json

# Now run with zero connection flags
trino-super-cli --query "SELECT 1"
```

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

### Config File

**Default location**: `~/.config/trino-super-cli/config.properties`

**Format**: key=value properties file (`#` comments, blank lines ignored).

```properties
# ~/.config/trino-super-cli/config.properties
host=trino.example.com
port=8080
ssl=true
insecure=false
user=admin
password=secret
catalog=hive
schema=default
format=table
```

**Supported keys**: `host`, `port`, `ssl`, `insecure`, `catalog`, `schema`, `user`, `password`, `format`

**Variable expansion**: Use `${ENV_VAR}` in values to reference environment variables:

```properties
host=${TRINO_HOST}
user=${TRINO_USER}
password=${TRINO_PASSWORD}
port=${TRINO_PORT}
```

This allows sharing a config template across environments where credentials differ.

**Precedence**: CLI flags > environment variables > config file values > built-in defaults

With a config file or environment variables, commands become much shorter:

```bash
trino-super-cli --action list-catalogs
trino-super-cli --action list-tables --schema default
```

Use `--config` to specify a custom config file path:

```bash
trino-super-cli --config /path/to/config.properties --action list-catalogs
```

## Output Formats

### Table format

Aligned columns using tabwriter. Default for actions.

```bash
trino-super-cli --action list-catalogs
```

```text
Catalog
-------
hive
system
```

### JSON format

Machine-readable JSON array. Default for `--query` mode.

```bash
trino-super-cli --action list-catalogs --format json
```

```json
[
  {
    "Catalog": "hive"
  },
  {
    "Catalog": "system"
  }
]
```

Force JSON for queries or table for actions:

```bash
# JSON query output (default)
trino-super-cli --host localhost --user admin --password secret \
  --query "SELECT * FROM hive.default.users LIMIT 5" --format json

# Table query output
trino-super-cli --host localhost --user admin --password secret \
  --query "SELECT * FROM hive.default.users LIMIT 5" --format table
```

## Project Structure

```text
trino-super-cli/
├── main.go                          # Entry point, CLI dispatch
├── internal/
│   ├── action/
│   │   ├── action.go                # Action types, SQL generation, execution
│   │   └── scrape.go                # Full cluster scrape logic
│   ├── config/
│   │   └── config.go                # Flag parsing and validation
│   ├── configfile/
│   │   └── configfile.go            # Config file parsing (key=value)
│   ├── formatter/
│   │   └── formatter.go             # Table and JSON output formatting
│   ├── trino/
│   │   ├── client.go                # Trino REST API client
│   │   └── types.go                 # Error types
│   └── version/
│       └── version.go               # Version info (set at build time)
└── tests/
    └── integration/
        └── integration_test.go      # End-to-end tests (httptest server)
```

## Development

Run the test suite:

```bash
go test ./... -count=1
```

This project uses zero external dependencies — only the Go standard library.
