# Implementation Plan: Fix Security Vulnerabilities & Bugs

**Branch**: `011-fix-security-vulns` | **Date**: 2026-04-18 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/011-fix-security-vulns/spec.md`

## Summary

Fix 10 identified security vulnerabilities and bugs across the trino-super-cli codebase: SQL injection via unquoted identifiers, missing HTTP client timeout, plaintext credential exposure, unrestricted env var expansion, unbounded pagination, inaccurate DDL/DML detection, naive LIMIT detection, and a panic guard. All fixes maintain backward compatibility with no breaking changes.

## Technical Context

**Language/Version**: Go 1.25.0
**Primary Dependencies**: Go standard library only (fmt, strings, strconv, os, net/http, crypto/tls, encoding/base64, encoding/json, io, bufio, text/tabwriter, regexp)
**Storage**: File-based config (~/.config/trino-super-cli/config.properties)
**Testing**: Go testing package (go test), table-driven tests
**Target Platform**: Linux, macOS (cross-compiled binaries)
**Project Type**: CLI tool
**Performance Goals**: HTTP requests must time out within configured duration (default 60s)
**Constraints**: No external dependencies; backward-compatible; no breaking changes to CLI interface
**Scale/Scope**: Single-user CLI tool; no concurrency concerns

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Simplicity First | PASS | All fixes are minimal, targeted changes to existing code. No new abstractions or patterns beyond what each fix requires. `quoteIdent` helper is the only new function needed. |
| II. CLI Excellence | PASS | New `--timeout` flag follows existing flag conventions. Warnings go to stderr. Exit codes unchanged. |
| III. Code Quality | PASS | Fixes improve code quality — explicit error handling, proper input validation, no panics. |
| IV. Test-Driven Development | PASS | Each fix requires new or updated unit tests. Table-driven test pattern for identifier quoting and DDL/DML detection. |
| V. User Experience | PASS | Warnings are actionable. Timeout error is clear. No behavior changes for valid existing inputs. |
| VI. Agent-Friendly Design | PASS | New `--timeout` flag is explicit (no interactive prompt). Warnings to stderr don't affect JSON stdout. |

**Gate Result**: PASS — all principles satisfied. No violations to track.

## Project Structure

### Documentation (this feature)

```text
specs/011-fix-security-vulns/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── spec.md              # Feature specification
├── checklists/
│   └── requirements.md  # Spec quality checklist
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
internal/
├── action/
│   ├── action.go          # FR-001: quoteIdent() helper + update GenerateSQL
│   ├── action_test.go     # Tests for quoting in action.go
│   ├── scrape.go          # FR-001: quoteIdent() calls in scrape queries
│   └── scrape_test.go     # Tests for quoting in scrape.go
├── config/
│   ├── config.go          # FR-002: Timeout field, MergeFromEnv/MergeFromFile, --timeout flag
│   ├── config_test.go     # Tests for timeout config merge
│   └── config_merge_test.go
├── configfile/
│   ├── configfile.go      # FR-004: Restricted env var expansion
│   ├── configfile_test.go # Tests for restricted expansion
├── formatter/
│   └── formatter.go       # No changes
├── trino/
│   ├── client.go          # FR-002: HTTP timeout, FR-005: pagination limit, FR-008: panic guard
│   ├── client_test.go     # Tests for timeout, pagination, panic guard
│   ├── types.go           # No changes
│   └── types_test.go
main.go                     # FR-003: plaintext warning, FR-006: DDL/DML fix, FR-007: LIMIT fix, FR-002: --timeout flag
main_test.go                # Tests for DDL/DML, LIMIT, warning output
```

**Structure Decision**: Existing project structure — no new files or packages needed. All changes are modifications to existing files. The `quoteIdent` helper will live in `internal/action/action.go` alongside the SQL generation functions that use it.

## Complexity Tracking

> No violations — table left empty per constitution gate result.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| (none)    |            |                                      |
