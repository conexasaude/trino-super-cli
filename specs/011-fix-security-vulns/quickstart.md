# Quickstart: Fix Security Vulnerabilities & Bugs

**Branch**: `011-fix-security-vulns` | **Date**: 2026-04-18

## Prerequisites

- Go 1.25.0+
- No new dependencies required (standard library only)

## Files to Modify

| File | Changes |
|------|---------|
| `internal/action/action.go` | Add `quoteIdent()` helper; update `GenerateSQL()` to quote identifiers |
| `internal/action/scrape.go` | Update all 3 SQL queries to use `quoteIdent()` |
| `internal/trino/client.go` | Add timeout param to `NewClient()`; add pagination limit; fix panic guard in `Error()` |
| `internal/config/config.go` | Add `Timeout` field; `--timeout` flag; env/config merge support |
| `internal/configfile/configfile.go` | Replace `os.ExpandEnv` with restricted `expandTrinoVars` |
| `main.go` | Add `--timeout` flag; add plaintext credential warning; update `applyLimit` regex; update `isDDLorDML` |
| `*_test.go` | Add/update tests for all changes |

## New Files

None — all changes are modifications to existing files.

## New CLI Flag

```
--timeout INT    HTTP request timeout in seconds (default: 60)
```

## New Environment Variable

```
TRINO_TIMEOUT    HTTP request timeout in seconds (default: 60)
```

## New Config Key

```properties
timeout=60
```

## Testing

```bash
# Run all tests
go test ./...

# Run specific package tests
go test ./internal/action/...
go test ./internal/trino/...
go test ./internal/config/...
go test ./internal/configfile/...
```
