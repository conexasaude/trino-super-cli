# Quickstart: Project README

## Scenario 1: First-time user installs and runs a query

```bash
# Build
go build -o trino-super-cli .

# Run a query
./trino-super-cli --host localhost --user admin --password secret \
  --query "SELECT 1"
```

Expected: JSON output with query result.

## Scenario 2: User lists catalogs using an action

```bash
./trino-super-cli --host localhost --user admin --password secret \
  --action list-catalogs
```

Expected: Table output listing all catalogs.

## Scenario 3: User configures a config file for convenience

```bash
# Create config
mkdir -p ~/.config/trino-super-cli
cat > ~/.config/trino-super-cli/config.properties << 'EOF'
host=trino.example.com
port=8080
ssl=true
user=admin
password=secret
EOF

# Now commands are shorter
./trino-super-cli --action list-catalogs
```

Expected: Table output using config file values.

## Scenario 4: User scrapes the full cluster

```bash
./trino-super-cli --action scrape
```

Expected: Nested indented hierarchy of catalogs, schemas, tables, and columns.

## Scenario 5: User describes a specific table

```bash
./trino-super-cli --action describe --catalog hive --schema default --table users
```

Expected: Table showing column names and types.

## Scenario 6: User gets JSON output

```bash
./trino-super-cli --action list-catalogs --format json
```

Expected: JSON array of catalog objects.

## Scenario 7: Developer runs the test suite

```bash
go test ./... -count=1
```

Expected: All packages pass.
