# trino-super-cli Development Guidelines

Auto-generated from all feature plans. Last updated: 2026-06-11

## Active Technologies
- Go 1.22+ (existing project) + Go standard library only (bufio, fmt, os, strconv, strings) (001-trino-cli-connect)
- File-based config (~/.config/trino-super-cli/config.properties) (001-trino-cli-connect)
- Go 1.22+ (existing project) + Go standard library only (fmt, strings, text/tabwriter, encoding/json, io, os) (003-cluster-discover)
- N/A (reads from Trino cluster via REST API) (003-cluster-discover)
- N/A — Markdown documentation only (004-readme)
- Go 1.25.0 (existing binary, no code changes needed) + None (skill is a documentation/configuration artifact) (008-trino-query-skill)
- Go 1.25.0 (existing project) + Go toolchain cross-compilation (GOOS/GOARCH) (009-cross-platform-binaries)
- Go 1.25.0 + Go standard library only (os, strconv, strings) (010-env-var-connection)
- Go 1.25.0 + Go standard library only (fmt, strings, strconv, os, net/http, crypto/tls, encoding/base64, encoding/json, io, bufio, text/tabwriter, regexp) (011-fix-security-vulns)
- N/A — Claude Code skill artifacts (SKILL.md files with YAML frontmatter) + Claude Code skill framework, existing Makefile targets (`make build`, `make install`) (012-install-binary-skill)
- Go 1.25.0 + Go standard library only (`net/http`, `crypto/rand`, `crypto/sha256`, `encoding/json`, `os/exec`, `net`) (013-trino-oauth2-auth)
- Token cache files at `~/.config/trino-super-cli/tokens/<host>-<port>.json` (permissions `0600`) (013-trino-oauth2-auth)

- Go 1.22+ + Go standard library only (net/http, (001-trino-cli-connect)

## Project Structure

```text
src/
tests/
```

## Commands

# Add commands for Go 1.22+

## Code Style

Go 1.22+: Follow standard conventions

## Recent Changes
- 013-trino-oauth2-auth: Added Go 1.25.0 + Go standard library only (`net/http`, `crypto/rand`, `crypto/sha256`, `encoding/json`, `os/exec`, `net`)
- 012-install-binary-skill: Added N/A — Claude Code skill artifacts (SKILL.md files with YAML frontmatter) + Claude Code skill framework, existing Makefile targets (`make build`, `make install`)
- 011-fix-security-vulns: Added Go 1.25.0 + Go standard library only (fmt, strings, strconv, os, net/http, crypto/tls, encoding/base64, encoding/json, io, bufio, text/tabwriter, regexp)


<!-- MANUAL ADDITIONS START -->
<!-- MANUAL ADDITIONS END -->
