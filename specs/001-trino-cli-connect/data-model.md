# Data Model: Trino CLI Connection

**Feature**: 001-trino-cli-connect
**Date**: 2026-04-17

## Entities

### Config

CLI configuration parsed from flags and stdin.

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| Host | string | Yes | - | Trino server hostname |
| Port | int | No | 8080 | Trino server port |
| SSL | bool | No | false | Use HTTPS |
| Insecure | bool | No | false | Skip TLS cert verification |
| Catalog | string | No | "" | Session catalog |
| Schema | string | No | "" | Session schema |
| User | string | Yes | - | Username for auth |
| Password | string | Yes | - | Password for auth |
| Query | string | Conditional | "" | SQL query from --query flag |
| Format | string | No | "json" | Output format (only "json" in v1) |

**Validation rules**:
- Host MUST be non-empty
- User MUST be non-empty
- Password MUST be non-empty
- Exactly one of Query or stdin MUST be provided
- Format MUST be "json" (only supported value in v1)
- If Insecure is true, SSL SHOULD be true (warn if not)

### StatementRequest

The HTTP request sent to Trino.

| Field | Type | Description |
|-------|------|-------------|
| Query | string | SQL statement (body) |
| User | string | X-Trino-User header |
| Source | string | X-Trino-Source header ("trino-super-cli") |
| Catalog | string | X-Trino-Catalog header (optional) |
| Schema | string | X-Trino-Schema header (optional) |

### StatementResponse

Parsed Trino API response per page.

| Field | Type | Description |
|-------|------|-------------|
| ID | string | Query identifier |
| InfoURI | string | Query info URL |
| NextURI | string | URL for next page (empty = last page) |
| Columns | []Column | Column metadata |
| Data | [][]interface{} | Row data as positional arrays |
| Error | *QueryError | Error details if query failed |
| Stats | QueryStats | Execution statistics |

### Column

Column metadata from Trino response.

| Field | Type | Description |
|-------|------|-------------|
| Name | string | Column name (used as JSON key) |
| Type | string | Trino type (varchar, bigint, etc.) |

### QueryError

Error details from Trino response.

| Field | Type | Description |
|-------|------|-------------|
| Message | string | Human-readable error description |
| ErrorCode | int | Trino error code |
| ErrorName | string | Trino error name (e.g., SYNTAX_ERROR) |
| ErrorType | string | INTERNAL, USER, INSUFFICIENT_RESOURCES |
| ErrorLocation | *ErrorLocation | Line/column of error (optional) |

### ErrorLocation

Position of an error in the SQL query.

| Field | Type | Description |
|-------|------|-------------|
| LineNumber | int | 1-based line number |
| ColumnNumber | int | 1-based column number |

### QueryStats

Execution statistics from Trino.

| Field | Type | Description |
|-------|------|-------------|
| State | string | RUNNING, FINISHED, FAILED, CANCELED |
| ProcessedRows | int64 | Rows processed |
| WallTimeMillis | int64 | Wall time elapsed |

### ResultRow

Output representation: a JSON object mapping column names to values.

| Field | Type | Description |
|-------|------|-------------|
| [key] | interface{} | Column name → value mapping |

Example: `{"name": "Alice", "age": 30}`

## Entity Relationships

```text
Config
  │
  ├── creates ──► StatementRequest
  │                  │
  │                  └── produces ──► StatementResponse (paginated)
  │                                      │
  │                                      ├── Column[]
  │                                      ├── Data[][] ──► ResultRow[] (output)
  │                                      ├── QueryError (on error)
  │                                      └── QueryStats
  │
  └── reads ────► Query (from --query flag or stdin)
```

## State Transitions

### Query Execution Flow

```text
[Parse Config] → [Validate Flags] → [Read Query]
                                          │
                                    ┌─────┴──────┐
                                    │ DDL/DML?   │
                                    └─────┬──────┘
                                     Yes  │  No
                                   ┌──┴──┐ └──► [POST /v1/statement]
                                   │Error│          │
                                   └─────┘    ┌─────┴──────┐
                                              │ Has Error? │
                                              └─────┬──────┘
                                               Yes  │  No
                                             ┌──┴──┐ └──► [Has nextUri?]
                                             │Error│       │       │
                                             └─────┘     Yes      No
                                                          │       │
                                                    [GET nextUri]  │
                                                          │       │
                                                          └──► [Map Data → ResultRow[]]
                                                                     │
                                                                [JSON → stdout]
                                                                     │
                                                                 [Exit 0]
```
