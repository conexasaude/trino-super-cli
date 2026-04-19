# Research: Fix Security Vulnerabilities & Bugs

**Branch**: `011-fix-security-vulns` | **Date**: 2026-04-18

## R1: Trino Identifier Quoting

**Decision**: Use double-quote identifier quoting (`"ident"`) with `""` escape for embedded quotes.

**Rationale**: Trino follows ANSI SQL standard — identifiers are quoted with double quotes, embedded double quotes are escaped by doubling them. Quoted identifiers are case-sensitive; unquoted are folded to lowercase.

**Implementation**: A `quoteIdent(s string) string` helper function:
```go
func quoteIdent(s string) string {
    return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
```

**Affected queries**:
- `SHOW SCHEMAS FROM {catalog}` → `SHOW SCHEMAS FROM "catalog"`
- `SELECT ... FROM {catalog}.information_schema.tables WHERE table_schema = '{schema}'` → `SELECT ... FROM "catalog".information_schema.tables WHERE table_schema = 'schema'` (schema value stays as string literal — already single-quoted)
- `SHOW COLUMNS FROM {catalog}.{schema}.{table}` → `SHOW COLUMNS FROM "catalog"."schema"."table"`

**Alternatives considered**:
- Parameterized queries: Trino REST API's `/v1/statement` endpoint does not support parameterized queries — it only accepts raw SQL strings. Not an option.
- Single-quote escaping for WHERE values: The `table_schema = '{schema}'` uses a string literal, not an identifier. The value comes from Trino's own query results (the Schema column), so it's already a valid Trino string. We should still escape single quotes in the value by doubling them (`''`).

## R2: HTTP Client Timeout

**Decision**: Add `Timeout` field to `http.Client`, configurable via `--timeout` flag (default 60s), `TRINO_TIMEOUT` env var, and `timeout` config key.

**Rationale**: Go's `http.Client.Timeout` covers the entire request lifecycle (dial, TLS handshake, reads, following redirects). A 60s default is reasonable for analytical queries. The flag/env/config pattern matches existing conventions in the codebase.

**Implementation**:
- Add `Timeout int` field to `config.Config`
- Add `--timeout` flag with default 60 in `ParseFlags`
- Add `TRINO_TIMEOUT` handling in `MergeFromEnv`
- Add `timeout` handling in `MergeFromFile`
- Pass timeout to `trino.NewClient`
- Set `http.Client{Timeout: time.Duration(timeout) * time.Second}`

**Alternatives considered**:
- Context-based cancellation: More complex, overkill for a single-request CLI tool. `http.Client.Timeout` is simpler and sufficient.
- Transport-level timeouts (DialTimeout, TLSHandshakeTimeout, ResponseHeaderTimeout): Too granular. The overall timeout is what matters to the user.

## R3: Plaintext Credential Warning

**Decision**: Print a warning to stderr when `--password` is provided without `--ssl`.

**Rationale**: Simple, non-blocking approach. Users on internal networks may intentionally use HTTP, so blocking would be too aggressive. A visible warning is the right balance.

**Implementation**: Add check in `main.go` after config validation:
```go
if cfg.Password != "" && !cfg.SSL {
    fmt.Fprintf(os.Stderr, "Warning: Sending credentials over unencrypted HTTP connection. Use --ssl to enable encryption.\n")
}
```

**Alternatives considered**:
- Block the request entirely: Too aggressive for internal/dev networks.
- Require confirmation: Breaks agent-friendly design and non-interactive usage.

## R4: Restricted Environment Variable Expansion

**Decision**: Replace `os.ExpandEnv` with a custom `expandTrinoVars` function that only resolves `${TRINO_*}` variables and warns on others.

**Rationale**: `os.ExpandEnv` allows unrestricted access to any env var, enabling credential exfiltration through a malicious config file. Restricting to `TRINO_*` prefixed vars limits the blast radius while preserving the intended use case.

**Implementation**: Custom `expandTrinoVars(s string) string` function using `os.Expand()` with a custom mapper:
```go
func expandTrinoVars(s string) string {
    return os.Expand(s, func(key string) string {
        if strings.HasPrefix(key, "TRINO_") {
            return os.Getenv(key)
        }
        fmt.Fprintf(os.Stderr, "Warning: config file references unsupported variable ${%s}; only TRINO_* variables are allowed\n", key)
        return "${" + key + "}"
    })
}
```

**Alternatives considered**:
- Silent empty string for non-TRINO vars: Surprising behavior, user wouldn't know why their config doesn't work.
- Allow all vars but log: Still allows exfiltration via error messages.

## R5: Pagination Safety Limit

**Decision**: Add a `maxPages` constant (1000) and count pages in the pagination loop. Return error when exceeded.

**Rationale**: 1000 pages is generous for any legitimate query. Prevents unbounded memory growth from buggy or malicious servers.

**Implementation**: Add page counter in `Client.Execute`:
```go
const maxPages = 1000
// ... in pagination loop:
pageCount++
if pageCount >= maxPages {
    return nil, fmt.Errorf("result exceeds maximum page limit (%d); use a more specific query to reduce result size", maxPages)
}
```

**Alternatives considered**:
- Row-count limit: Trino's pagination is page-based, not row-based. We can't know total rows until we've fetched all pages.
- Configurable limit: Over-engineering for a safety cap. 1000 is a reasonable hard limit.

## R6: DDL/DML Detection (Word Boundary)

**Decision**: Use `regexp` to match DDL/DML keywords at word boundaries, or check that the character after the keyword is a space/end-of-string.

**Rationale**: The current `strings.HasPrefix` check produces false positives (e.g., `"DELETE"` matching `"deleted_items"`). A word-boundary check is the minimal correct fix.

**Implementation**: Check keyword followed by whitespace or end-of-string:
```go
func isDDLorDML(query string) bool {
    trimmed := strings.TrimSpace(strings.ToUpper(query))
    for _, kw := range []string{"INSERT", "UPDATE", "DELETE", "CREATE", "DROP", "ALTER"} {
        if strings.HasPrefix(trimmed, kw) && (len(trimmed) == len(kw) || !isAlpha(trimmed[len(kw)])) {
            return true
        }
    }
    return false
}
```
Where `isAlpha` checks if the byte is a letter (so `"DELETE"` matches but `"DELETED_ITEMS"` doesn't because `_` would follow but we want to match only when the next char is NOT alphanumeric/underscore). Actually, we need: the keyword must be followed by a non-word character (space, paren, semicolon, etc.) or end-of-string.

**Simpler approach**: Just check `trimmed == kw || (!isAlphaDigitUnderscore(trimmed[len(kw)]) && trimmed[0:len(kw)] == kw)`.

**Even simpler**: Since we already uppercase, check that after the keyword prefix, the next char is a space, paren, or end of string:
```go
if strings.HasPrefix(trimmed, kw) {
    rest := trimmed[len(kw):]
    if rest == "" || rest[0] == ' ' || rest[0] == '\t' || rest[0] == '(' {
        return true
    }
}
```

**Alternatives considered**:
- Full SQL parser: Massive overkill for a simple keyword check.
- `regexp.MustCompile`: Adds regex dependency for something a simple character check handles.

## R7: LIMIT Clause Detection

**Decision**: Check for the `LIMIT` keyword as a standalone word appearing after the FROM/WHERE/GROUP BY/HAVING/ORDER BY clauses, using a case-insensitive whole-word search from the end of the query.

**Rationale**: A simple approach is to check for `\bLIMIT\b` as a regex pattern in the uppercased query. This avoids false positives from "limit" appearing in string literals or column names while correctly detecting `LIMIT N` at the end of the query.

**Implementation**: Use `regexp.MatchString`:
```go
var limitRegex = regexp.MustCompile(`(?i)\bLIMIT\s+\d+`)

func applyLimit(query string, limit int) string {
    if limit <= 0 {
        return query
    }
    if limitRegex.MatchString(query) {
        return query
    }
    return query + fmt.Sprintf(" LIMIT %d", limit)
}
```

**Note**: This still has a minor edge case with `LIMIT` inside string literals (e.g., `'the limit is 5'`), but this is an extremely rare scenario for a CLI query tool and the regex approach is a significant improvement over the current `strings.Contains`.

**Alternatives considered**:
- Full SQL parser: Overkill.
- Check only at end of query: Misses `LIMIT` in subqueries.
- No change: Current behavior causes incorrect behavior for queries with "limit" in string literals.

## R8: Panic Guard in UnsupportedStatementError

**Decision**: Add bounds check before accessing `parts[0]`.

**Rationale**: Trivial defensive fix — one `if` statement.

**Implementation**:
```go
func (e *UnsupportedStatementError) Error() string {
    trimmed := strings.TrimSpace(e.Query)
    parts := strings.Fields(trimmed)
    if len(parts) == 0 {
        return "Unsupported statement type: unknown"
    }
    return fmt.Sprintf("Unsupported statement type: %s", strings.ToUpper(parts[0]))
}
```

**Alternatives considered**: None — this is the only sensible fix.
