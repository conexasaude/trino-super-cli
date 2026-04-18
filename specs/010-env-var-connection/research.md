# Research: Environment Variable Connection Configuration

**Branch**: `010-env-var-connection` | **Date**: 2026-04-17

## R1: Environment Variable Reading in Go

**Decision**: Use `os.Getenv()` from the Go standard library.

**Rationale**: `os.Getenv` is the idiomatic way to read environment variables in Go. It returns an empty string for unset variables, which aligns with the spec requirement that empty strings are treated as unset.

**Alternatives considered**:
- `os.LookupEnv()` — Returns `(value, ok)` tuple. More explicit for detecting unset vs empty, but adds unnecessary complexity since we treat both as unset per FR-005.
- Third-party libraries (viper, envconfig) — Rejected per constitution principle I (Simplicity First) and project constraint of standard library only.

**Implementation note**: Use `os.Getenv()` and check for empty string. No need for `LookupEnv` since the behavior is identical for our use case (empty = unset).

## R2: Config File Variable Expansion

**Decision**: Use `os.ExpandEnv()` on parsed config values.

**Rationale**: `os.ExpandEnv` handles `${VAR}` syntax natively and resolves undefined variables to empty strings — exactly matching the spec requirements (FR-003, FR-004). It's part of the standard library, requires no new dependencies.

**Alternatives considered**:
- Custom regex-based expansion — Rejected. More code for the same result; `os.ExpandEnv` is purpose-built for this.
- `os.Expand()` with custom mapper — More flexible but unnecessary overhead when `os.ExpandEnv` does exactly what we need.
- Shell exec interpolation — Rejected. Security risk and overkill for simple variable substitution.

**Implementation note**: Apply `os.ExpandEnv` to each value after the key=value split, before the empty-value check. This means `${UNSET_VAR}` resolves to "" and is skipped (treated as unset), matching existing empty-value behavior.

## R3: Configuration Precedence Pattern

**Decision**: CLI flags > environment variables > config file > built-in defaults.

**Rationale**: This is the industry-standard precedence for CLI tools, matching the behavior of psql (PG* env vars), mysql (MYSQL_* env vars), and AWS CLI (AWS_* env vars). Environment variables are lower precedence than explicit CLI flags but higher than config files, because they are session-scoped and can be changed per-invocation more easily than config files.

**Alternatives considered**:
- CLI flags > config file > env vars — Rejected. This would make env vars the lowest priority, defeating the purpose for CI/CD and container environments where env vars are the primary configuration mechanism.
- Env vars > CLI flags — Rejected. CLI flags should always have highest precedence for explicit overrides.

**Implementation note**: The `flagsSet` tracking mechanism already exists for flag precedence over config file. Extend it by inserting `MergeFromEnv` between `ParseFlags` and `MergeFromFile` in main.go.

## R4: Environment Variable Naming Convention

**Decision**: `TRINO_` prefix with uppercase field name (TRINO_HOST, TRINO_USER, TRINO_PASSWORD, TRINO_PORT, TRINO_SSL, TRINO_INSECURE, TRINO_CATALOG, TRINO_SCHEMA, TRINO_FORMAT).

**Rationale**: Follows established patterns from other database CLIs:
- PostgreSQL: PGHOST, PGUSER, PGPASSWORD, PGPORT
- MySQL: MYSQL_HOST, MYSQL_USER, MYSQL_PWD, MYSQL_TCP_PORT
- Trino CLI (official): TRINO_USER, TRINO_PASSWORD (the official Trino CLI already uses TRINO_ prefix)

The TRINO_ prefix is consistent with the project name and the official Trino CLI.

**Alternatives considered**:
- No prefix (HOST, USER, etc.) — Rejected. Too generic, risk of collision with system env vars.
- TRINO_SUPER_CLI_ prefix — Rejected. Verbose and inconsistent with Trino ecosystem conventions.

## R5: Error Message Format

**Decision**: List both CLI flag and environment variable in error messages for missing required configuration.

**Rationale**: Per FR-007, users must discover environment variable support through error messages. The format `--host (or TRINO_HOST)` makes both options visible without being verbose.

**Example**:
```
Error: missing required configuration: --host (or TRINO_HOST), --user (or TRINO_USER), --password (or TRINO_PASSWORD)
```
