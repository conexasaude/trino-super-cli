# Data Model: Trino Cluster Discovery

**Branch**: `003-cluster-discover` | **Date**: 2026-04-17

## Entities

### Catalog
Represents a Trino data source (top-level in the hierarchy).

| Field | Type | Description |
|-------|------|-------------|
| Name | string | Catalog name (e.g., "hive", "iceberg") |

### Schema
Represents a namespace within a catalog.

| Field  | Type   | Description |
|--------|--------|-------------|
| Name   | string | Schema name (e.g., "default", "raw") |
| Catalog | string | Parent catalog name |

### TableEntry
Represents a table or view within a schema.

| Field   | Type   | Description |
|---------|--------|-------------|
| Name    | string | Table or view name |
| Type    | string | "TABLE" or "VIEW" |
| Catalog | string | Parent catalog name |
| Schema  | string | Parent schema name |

### Column
Represents a column within a table or view.

| Field   | Type   | Description |
|---------|--------|-------------|
| Name    | string | Column name |
| Type    | string | Data type (e.g., "varchar", "integer", "bigint") |
| Catalog | string | Parent catalog name |
| Schema  | string | Parent schema name |
| Table   | string | Parent table/view name |

### ClusterInventory (scrape output)
Nested structure produced by the scrape action.

| Field    | Type       | Description |
|----------|------------|-------------|
| Catalogs | []CatalogEntry | Top-level list of catalogs and their children |

### CatalogEntry (nested)
A catalog with its schemas and their tables.

| Field   | Type          | Description |
|---------|---------------|-------------|
| Name    | string        | Catalog name |
| Schemas | []SchemaEntry | Schemas within this catalog |

### SchemaEntry (nested)
A schema with its tables/views.

| Field  | Type         | Description |
|--------|--------------|-------------|
| Name   | string       | Schema name |
| Tables | []TableEntry | Tables and views in this schema |

### TableEntry (nested, with columns)
A table or view with its columns.

| Field   | Type     | Description |
|---------|----------|-------------|
| Name    | string   | Table or view name |
| Type    | string   | "TABLE" or "VIEW" |
| Columns | []Column | Columns in this table/view |

## Relationships

```text
ClusterInventory
  └── CatalogEntry (1:N)
        └── SchemaEntry (1:N)
              └── TableEntry (1:N)
                    └── Column (1:N)
```

- Each Catalog has zero or more Schemas.
- Each Schema has zero or more Tables/Views.
- Each Table/View has one or more Columns.
- Views have the same column structure as Tables.

## Validation Rules

- `list-catalogs`: No additional parameters required.
- `list-schemas`: `--catalog` must be non-empty.
- `list-tables`: Both `--catalog` and `--schema` must be non-empty.
- `describe`: `--catalog`, `--schema`, and `--table` must all be non-empty.
- `scrape`: No additional parameters required (uses all catalogs).
