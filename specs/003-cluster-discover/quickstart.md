# Quickstart: Trino Cluster Discovery

## Prerequisites

- Trino cluster running and accessible
- Config file with connection settings (from feature 002), or pass flags manually

## List Catalogs

```bash
# With config file
trino-super-cli --action list-catalogs

# With flags
trino-super-cli --host localhost --user admin --password secret --action list-catalogs
```

Expected output:
```text
Catalog
--------
hive
iceberg
system
```

## List Schemas

```bash
trino-super-cli --action list-schemas --catalog hive
```

Expected output:
```text
Schema
--------
default
information_schema
raw
```

## List Tables (with view distinction)

```bash
trino-super-cli --action list-tables --catalog hive --schema default
```

Expected output:
```text
Name       Type
---------- -----
users      TABLE
orders     TABLE
user_view  VIEW
```

## Describe a Table

```bash
trino-super-cli --action describe --catalog hive --schema default --table users
```

Expected output:
```text
Column   Type
-------- ---------
id       integer
name     varchar
email    varchar
created  timestamp
```

## Full Cluster Scrape

```bash
trino-super-cli --action scrape
```

Expected output (table format):
```text
hive
  default
    users (TABLE)
      id: integer
      name: varchar
      email: varchar
    orders (TABLE)
      id: integer
      user_id: integer
      amount: decimal
    user_view (VIEW)
      id: integer
      name: varchar
  raw
    events (TABLE)
      id: bigint
      data: varchar
system
  runtime
    nodes (TABLE)
      node_id: varchar
      state: varchar
```

## JSON Output

```bash
# Any action with JSON format
trino-super-cli --action list-catalogs --format json
```

Expected output:
```json
[{"Catalog":"hive"},{"Catalog":"iceberg"},{"Catalog":"system"}]
```

## Error Examples

```bash
# Missing required --catalog
trino-super-cli --action list-schemas
# Error: action "list-schemas" requires --catalog flag

# Both --action and --query
trino-super-cli --action list-catalogs --query "SELECT 1"
# Error: --action and --query are mutually exclusive

# Neither --action nor --query
trino-super-cli --host localhost --user admin --password secret
# Error: provide either --action or --query
```

## Help

```bash
trino-super-cli --help
```
