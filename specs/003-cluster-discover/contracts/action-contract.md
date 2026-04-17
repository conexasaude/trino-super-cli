# Action Contract: Trino Cluster Discovery

**Branch**: `003-cluster-discover` | **Date**: 2026-04-17

## CLI Interface

### New Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--action` | string | "" | Action to execute: list-catalogs, list-schemas, list-tables, describe, scrape |
| `--table` | string | "" | Table name (required for describe action) |

### Modified Flags

| Flag | Change | Reason |
|------|--------|--------|
| `--format` | Accept "table" in addition to "json". Default: "table" when --action is set, "json" when --query is set. | Support human-readable output for actions |
| `--query` | No longer always required. Not required when --action is provided. | Actions generate SQL internally |

### Mutually Exclusive Modes

- `--action` and `--query` are mutually exclusive. Specifying both is a usage error (exit code 2).
- At least one of `--action` or `--query` must be provided. Specifying neither is a usage error (exit code 2).

## Actions

### list-catalogs

**Required flags**: --action list-catalogs, plus connection settings (--host, --user, --password)
**Optional flags**: --format (default: table)

**SQL generated**: `SHOW CATALOGS`

**Output (table format)**:
```text
Catalog
--------
hive
iceberg
system
```

**Output (JSON format)**:
```json
[{"Catalog":"hive"},{"Catalog":"iceberg"},{"Catalog":"system"}]
```

**Exit codes**: 0 = success, 1 = connection/query error, 2 = usage error

---

### list-schemas

**Required flags**: --action list-schemas, --catalog, plus connection settings
**Optional flags**: --format (default: table)

**SQL generated**: `SHOW SCHEMAS FROM {catalog}`

**Output (table format)**:
```text
Schema
--------
default
information_schema
raw
```

**Output (JSON format)**:
```json
[{"Schema":"default"},{"Schema":"information_schema"},{"Schema":"raw"}]
```

**Exit codes**: 0 = success, 1 = connection/query error, 2 = usage error (missing --catalog)

---

### list-tables

**Required flags**: --action list-tables, --catalog, --schema, plus connection settings
**Optional flags**: --format (default: table)

**SQL generated**: `SELECT table_name, table_type FROM {catalog}.information_schema.tables WHERE table_schema = '{schema}'`

**Output (table format)**:
```text
Name       Type
---------- -----
users      TABLE
orders     TABLE
user_view  VIEW
```

**Output (JSON format)**:
```json
[{"Name":"users","Type":"TABLE"},{"Name":"orders","Type":"TABLE"},{"Name":"user_view","Type":"VIEW"}]
```

**Exit codes**: 0 = success, 1 = connection/query error, 2 = usage error (missing --catalog or --schema)

---

### describe

**Required flags**: --action describe, --catalog, --schema, --table, plus connection settings
**Optional flags**: --format (default: table)

**SQL generated**: `SHOW COLUMNS FROM {catalog}.{schema}.{table}`

**Output (table format)**:
```text
Column   Type
-------- ---------
id       integer
name     varchar
email    varchar
```

**Output (JSON format)**:
```json
[{"Column":"id","Type":"integer"},{"Column":"name","Type":"varchar"},{"Column":"email","type":"varchar"}]
```

**Exit codes**: 0 = success, 1 = connection/query error, 2 = usage error (missing --catalog, --schema, or --table)

---

### scrape

**Required flags**: --action scrape, plus connection settings
**Optional flags**: --format (default: table)

**SQL generated** (sequential):
1. `SHOW CATALOGS`
2. For each catalog: `SHOW SCHEMAS FROM {catalog}`
3. For each schema: `SELECT table_name, table_type FROM {catalog}.information_schema.tables WHERE table_schema = '{schema}'`
4. For each table/view: `SHOW COLUMNS FROM {catalog}.{schema}.{table_name}`

**Output (table format)**: Indented hierarchy showing the full cluster structure.

**Output (JSON format)**: Nested object structure:
```json
{
  "catalogs": [
    {
      "name": "hive",
      "schemas": [
        {
          "name": "default",
          "tables": [
            {
              "name": "users",
              "type": "TABLE",
              "columns": [
                {"name": "id", "type": "integer"},
                {"name": "name", "type": "varchar"}
              ]
            }
          ]
        }
      ]
    }
  ],
  "warnings": ["schema hive.inaccessible: access denied"]
}
```

**Exit codes**: 0 = success (may include warnings), 1 = connection error, 2 = usage error

**Error handling**: If a catalog, schema, or table query fails (e.g., permission denied), the scrape records a warning and continues to the next item. Warnings are printed to stderr and included in JSON output.
