# Research: Trino CLI Connection

**Feature**: 001-trino-cli-connect
**Date**: 2026-04-17

## Trino REST API

### Statement Execution Endpoint

- **Endpoint**: `POST /v1/statement`
- **Body**: Raw SQL as plain text (`Content-Type: text/plain`)
- **Default Port**: 8080

### Authentication

- HTTP Basic Auth: `Authorization: Basic <base64(user:password)>`
- Username also sent as `X-Trino-User` header for session tracking

### Required Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Content-Type` | Yes | `text/plain` |
| `X-Trino-User` | Yes | Username for session |
| `X-Trino-Source` | No | Source identifier (e.g., `trino-super-cli`) |
| `X-Trino-Catalog` | No | Session catalog (optional per FR-014) |
| `X-Trino-Schema` | No | Session schema (optional per FR-014) |

### Pagination Protocol

1. POST SQL to `/v1/statement`
2. Parse response for `nextUri` field
3. GET `nextUri` until response has no `nextUri`
4. Aggregate all `data` arrays into final result

### Response Structure

```json
{
  "id": "20230417_123456_00001_abcd",
  "infoUri": "http://trino:8080/ui/query.html?...",
  "nextUri": "http://trino:8080/v1/statement/.../0",
  "columns": [
    {"name": "column1", "type": "varchar"},
    {"name": "column2", "type": "bigint"}
  ],
  "data": [["value1", 100], ["value2", 200]],
  "stats": {
    "state": "RUNNING",
    "processedRows": 2,
    "wallTimeMillis": 150
  }
}
```

Final page: `nextUri` is absent/null, `stats.state` is `FINISHED`.

### Error Response Structure

```json
{
  "error": {
    "message": "line 1:1: mismatched input",
    "errorCode": 1,
    "errorName": "SYNTAX_ERROR",
    "errorType": "USER",
    "errorLocation": {"lineNumber": 1, "columnNumber": 1}
  }
}
```

Auth failure: HTTP 401 with error body.
Connection failure: no HTTP response (net/tcp error).

## Decision: CLI Framework

**Decision**: Use Go standard library `flag` package with custom usage
function.

**Rationale**:
- Constitution Principle I (Simplicity First): zero external
  dependencies for flag parsing.
- Constitution Technology Standards: "avoid pulling in libraries for
  tasks the standard library handles adequately."
- The tool is single-command with ~12 flags — `flag` handles this
  natively.
- Custom `flag.Usage` function provides rich help with examples,
  grouped flags, and descriptions.
- Shell completion can be added later via a simple bash script if
  needed.

**Alternatives considered**:
- `cobra`: Excellent for multi-command tools (kubectl, gh), but adds
  complexity and dependencies for a single-command tool. Migration
  path exists if subcommands are added later.
- `urfave/cli`: Similar to cobra, overkill for this scope.

## Decision: Project Layout

**Decision**: Idiomatic Go flat-package layout.

```
trino-super-cli/
├── main.go
├── internal/
│   ├── config/
│   ├── trino/
│   └── version/
├── go.mod
└── Makefile
```

**Rationale**: Follows Go community conventions for a single-binary
CLI. `internal/` prevents external imports. No `pkg/` directory needed
since there are no public libraries.

## Decision: HTTP Client Approach

**Decision**: Use Go `net/http` standard library directly.

**Rationale**:
- Constitution: minimize dependencies.
- The Trino API is simple: POST + paginated GETs with JSON responses.
- `net/http` with `http.Client` and custom `Transport` handles TLS,
  keep-alive, and connection pooling natively.
- `httptest.Server` provides everything needed for unit tests.

## Decision: Version Injection

**Decision**: Build-time ldflags.

**Rationale**: Standard Go pattern. Zero runtime cost. Variables set
via `-ldflags` at build time:
- `internal/version.Version`
- `internal/version.GitCommit`
- `internal/version.BuildDate`

## Decision: DDL/DML Detection

**Decision**: Client-side prefix check on the trimmed, uppercased SQL.

**Rationale**: Simple string prefix check for `INSERT`, `UPDATE`,
`DELETE`, `CREATE`, `DROP`, `ALTER` statements. This catches the vast
majority of DDL/DML. Edge cases (comments before statement) are
acceptable in v1 — the server will also reject what the client misses.
