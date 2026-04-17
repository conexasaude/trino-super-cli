# Research: List Tables Comment Column

**Date**: 2026-04-17 | **Branch**: `006-list-tables-comment`

## Decision: Add table_comment to list-tables SQL query

**Decision**: Change the `list-tables` SQL from `SELECT table_name, table_type FROM ...` to `SELECT table_name, table_type, table_comment FROM ...`.

**Rationale**: The Trino information_schema.tables includes a `table_comment` column. Adding it to the SELECT gives us the data without any API changes.

**Alternatives considered**:
- Use a separate query to fetch comments: rejected — adds a round trip and complexity.
- Use `SHOW TABLES` instead: rejected — `SHOW TABLES` doesn't include table_type or comment in Trino.

## Decision: Rename table_comment to Comment in normalizeColumns

**Decision**: In the ListTables case of `normalizeColumns`, add `table_comment` → `Comment` renaming (same pattern as `table_name` → `Name`).

**Rationale**: Consistent with the Describe action which preserves the Comment key. Clean, user-facing column names.

## Decision: Modify formatter sortedKeys to put Comment last

**Decision**: Modify `sortedKeys` in `formatter.go` to sort alphabetically but move "Comment" to the end. This applies to all actions uniformly.

**Rationale**: The formatter sorts columns alphabetically, which puts "Comment" (C) before "Name" (N) and "Type" (T). The user wants Comment as the last column. A simple sort rule is the cleanest fix — it applies to both `list-tables` and `describe` without any action-specific logic.

**Alternatives considered**:
- Pass explicit column order through the pipeline: rejected — adds complexity, changes function signatures across multiple packages.
- Rename "Comment" to something that sorts last (e.g., "Description"): rejected — breaks the Trino-native naming convention and constitution principle VI.
- Rebuild maps with ordered keys: rejected — Go maps are inherently unordered; doesn't solve the problem.
