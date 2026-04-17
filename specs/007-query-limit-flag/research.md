# Research: Query Limit Flag

**Date**: 2026-04-17 | **Branch**: `007-query-limit-flag`

## Decision: Append LIMIT N to query string

**Decision**: When in query mode (`--query`), append ` LIMIT N` to the SQL query string before sending to Trino. Do not modify if the query already contains `LIMIT` (case-insensitive).

**Rationale**: Simplest approach. Trino supports `LIMIT` on all SELECT statements. Appending to the string avoids changing any API signatures. The existing-LIMIT check prevents double-limiting.

**Alternatives considered**:
- Use Trino's fetch size / page size: rejected — Trino pagination controls page size, not total rows. Would require client-side row counting.
- Truncate results client-side after fetching: rejected — wasteful, fetches all data then discards.
- Parse and modify the SQL AST: rejected — over-engineered for a CLI tool.

## Decision: Case-insensitive LIMIT detection via strings.Contains

**Decision**: Use `strings.Contains(strings.ToUpper(query), "LIMIT")` to detect existing LIMIT clauses.

**Rationale**: Covers all common cases (LIMIT, limit, Limit). Edge cases like a column named "unLIMITed" would cause a false positive, but this is extremely unlikely in practice and the consequence is just that the user's query runs without an added limit — safe behavior.

**Alternatives considered**:
- Regex `\bLIMIT\b`: rejected — adds complexity for marginal benefit.
- SQL parser: rejected — massive overkill.

## Decision: Store Limit in Config with default 200

**Decision**: Add a `Limit` field to the `Config` struct with a default value of 200. Parse it via `--limit` flag. Only apply it in `runQuery()` in main.go, not in `runAction()`.

**Rationale**: Follows the existing pattern for all other flags. The limit is applied in `runQuery()` by modifying the query string before calling `client.Execute()`.
