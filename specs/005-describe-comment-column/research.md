# Research: Describe Comment Column

**Date**: 2026-04-17 | **Branch**: `005-describe-comment-column`

## Decision: Remove Comment column deletion

**Decision**: Remove `delete(row, "Comment")` from `normalizeColumns()` in `action.go:141`.

**Rationale**: The Trino `SHOW COLUMNS FROM catalog.schema.table` statement returns columns: Column, Type, Extra, Comment. The current code renames Column→Name, deletes Extra and Comment. Since the spec requires Comment to be visible, we simply stop deleting it. The Extra column continues to be deleted as before.

**Alternatives considered**:
- Add a `--show-comment` flag: rejected — adds unnecessary complexity for a default-on behavior.
- Rename Comment to Description: rejected — preserving the Trino-native column name is more predictable and agent-friendly (constitution principle VI).

## Decision: No query changes needed

**Decision**: Keep the existing `SHOW COLUMNS FROM` SQL unchanged.

**Rationale**: The query already returns the Comment field. The issue is purely in the client-side normalization that strips it.
