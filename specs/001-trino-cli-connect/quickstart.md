# Quickstart: Trino Super CLI

## Prerequisites

- Go 1.22+ installed
- A running Trino cluster (local or remote)

## Build

```bash
# Clone the repository
git clone <repo-url> && cd trino-super-cli

# Build the binary
make build

# Or build manually
go build -o bin/trino-super-cli .
```

The binary is produced at `bin/trino-super-cli`.

## Install

```bash
# Copy to PATH
make install
# Or manually
cp bin/trino-super-cli /usr/local/bin/
```

## First Query

### Using --query flag

```bash
trino-super-cli \
  --host localhost \
  --user admin \
  --password "" \
  --query "SELECT 1"
```

Expected output:
```json
[{"_col0": 1}]
```

### Using stdin

```bash
echo "SELECT 1" | trino-super-cli \
  --host localhost \
  --user admin \
  --password ""
```

### With catalog and schema

```bash
trino-super-cli \
  --host localhost \
  --user admin \
  --password "" \
  --catalog hive \
  --schema default \
  --query "SHOW TABLES"
```

### With SSL

```bash
trino-super-cli \
  --host trino.example.com \
  --port 443 \
  --ssl \
  --user admin \
  --password secret \
  --query "SELECT version()"
```

### With self-signed certificate

```bash
trino-super-cli \
  --host trino-dev.local \
  --ssl \
  --insecure \
  --user admin \
  --password dev-password \
  --query "SELECT 1"
```

## Discover Cluster

```bash
# List available catalogs
trino-super-cli --host localhost --user admin --password "" \
  --query "SHOW CATALOGS"

# List schemas in a catalog
trino-super-cli --host localhost --user admin --password "" \
  --catalog hive --query "SHOW SCHEMAS"

# List tables in a schema
trino-super-cli --host localhost --user admin --password "" \
  --catalog hive --schema default --query "SHOW TABLES"

# Describe a table
trino-super-cli --host localhost --user admin --password "" \
  --query "DESCRIBE hive.default.my_table"
```

## Pipe to Other Tools

```bash
# Pretty print with jq
trino-super-cli --host localhost --user admin --password "" \
  --query "SELECT * FROM hive.default.users LIMIT 10" | jq .

# Count results
trino-super-cli --host localhost --user admin --password "" \
  --query "SELECT * FROM hive.default.users" | jq 'length'

# Filter results
trino-super-cli --host localhost --user admin --password "" \
  --query "SELECT * FROM hive.default.users" | jq '.[] | select(.age > 30)'
```

## Help

```bash
trino-super-cli --help
trino-super-cli --version
```

## Run Tests

```bash
# Unit tests
make test

# All tests (unit + integration, requires Trino)
make test-all

# Build and test
make ci
```
