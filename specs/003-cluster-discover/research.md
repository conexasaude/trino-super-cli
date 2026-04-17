# Research: Trino Cluster Discovery

**Branch**: `003-cluster-discover` | **Date**: 2026-04-17

## R1: Trino SQL for metadata discovery

**Decision**: Use `SHOW` statements for simple listing and `information_schema` queries for distinguishing views from tables.

**Rationale**:
- `SHOW CATALOGS` returns all available catalogs — simplest approach.
- `SHOW SCHEMAS FROM <catalog>` returns schemas in a catalog.
- `SHOW TABLES FROM <catalog>.<schema>` returns tables BUT does not distinguish views from tables.
- `SELECT table_name, table_type FROM <catalog>.information_schema.tables WHERE table_schema = ?` returns both tables and views with `table_type` column ('BASE TABLE' vs 'VIEW').
- `SHOW COLUMNS FROM <catalog>.<schema>.<table>` returns column name, type, and extra info.

For `list-tables`: Use `information_schema.tables` query to provide table/view distinction as required by FR-004.
For `describe`: Use `SHOW COLUMNS` which returns Column, Type, Extra, Comment.
For `scrape`: Combine all of the above in sequence.

**Alternatives considered**:
- Using only `SHOW TABLES` without view distinction — rejected because FR-004 requires distinguishing views.
- Querying `information_schema.columns` instead of `SHOW COLUMNS` for describe — `SHOW COLUMNS` is simpler and returns the same data.

## R2: Output format strategy

**Decision**: Use `text/tabwriter` from stdlib for table formatting. Extend `--format` flag to accept "table" in addition to "json". Default format differs by mode.

**Rationale**:
- `text/tabwriter` is in Go stdlib — zero external deps, aligned with Principle I.
- Produces aligned columnar output suitable for terminal display.
- `--format` flag already exists (currently only accepts "json"). Extending it to accept "table" is minimal change.
- Actions default to "table" format, --query defaults to "json" format. The user can override with `--format`.

**Alternatives considered**:
- Using a third-party table library (e.g., tablewriter) — rejected, violates zero-external-dep constraint.
- Building a custom padding formatter — tabwriter already does this in stdlib.
- Separate `--output` flag — rejected, `--format` already exists and is the natural place.

## R3: Scrape architecture

**Decision**: Sequential query execution with error accumulation. Each level (catalogs → schemas → tables → columns) queries one level at a time, collecting results into a nested structure. Permission errors are recorded as warnings and skipped.

**Rationale**:
- Sequential is simplest and most predictable — no concurrency complexity.
- Trino handles one query at a time per user anyway in most deployments.
- Error accumulation (continue-on-error) matches FR-011 requirement.
- Nested output structure matches the clarification (nested hierarchy).

**Alternatives considered**:
- Parallel queries per catalog — rejected, adds complexity, Trino may rate-limit.
- Single massive UNION ALL query — rejected, different catalogs may need different query contexts.
- Pre-computing all SQL upfront then executing — unnecessary indirection for sequential execution.

## R4: --action and --query mutual exclusivity

**Decision**: Validate in `config.Validate()` that exactly one of `--action` or `--query` is provided. If neither is provided, error. If both, error.

**Rationale**:
- These are two distinct modes of operation — mutually exclusive by design.
- Validation in `Validate()` is the existing pattern for flag validation.
- Clear error messages guide the user to the correct usage.

**Alternatives considered**:
- Allowing both (action generates SQL, --query overrides) — rejected as confusing and unnecessary.
- Ignoring --query when --action is set — rejected, silent behavior violates Principle V.

## R5: New --table flag placement

**Decision**: Add `--table` as a new string flag in `config.Config`, alongside existing `--catalog` and `--schema`. Only required for the `describe` action, validated in action-specific validation.

**Rationale**:
- `--catalog` and `--schema` already exist as flags. `--table` follows the same pattern.
- Action-specific validation (describe requires --table, list-tables requires --schema, etc.) happens in the action package, not in config validation.
- Keeps Config as a flat bag of flags — no action-specific logic in config package.

**Alternatives considered**:
- Using positional arguments (e.g., `trino-super-cli describe hive.default.users`) — rejected, inconsistent with existing flag-only CLI.
- Combining catalog.schema.table into a single flag — rejected, less flexible and harder to validate.
