# Config File Contract: trino-super-cli

**Feature**: 002-config-file
**Date**: 2026-04-17

## Config File Location

### Default Path

```
~/.config/trino-super-cli/config.properties
```

XDG Base Directory compliant. Tool silently skips if file does not exist.

### Custom Path

```
trino-super-cli --config /path/to/config.properties --query "SELECT 1"
```

Error (exit code 2) if specified file does not exist or is unreadable.

## Config File Format

Key=value properties format:

```properties
# Trino connection settings
host=trino.example.com
port=443
ssl=true
insecure=false
catalog=hive
schema=default
user=admin
password=secret
format=json

# Blank lines and comments (#) are ignored
# Unknown keys produce a warning
```

### Format Rules

| Rule | Behavior |
|------|----------|
| Lines starting with `#` | Ignored as comments |
| Blank lines | Ignored |
| `key=value` | Parsed as property |
| `key=` (empty value) | Treated as unset |
| Line without `=` | Error: malformed line with file path and line number |
| Unknown key | Warning to stderr, continue |
| `query` key | Warning: "query is not supported in config file" |

### Supported Properties

| Property | Type | Maps to Flag |
|----------|------|-------------|
| host | string | --host |
| port | int | --port |
| ssl | bool (true/false) | --ssl |
| insecure | bool (true/false) | --insecure |
| catalog | string | --catalog |
| schema | string | --schema |
| user | string | --user |
| password | string | --password |
| format | string | --format |

### Type Coercion

| Property | Expected | Invalid |
|----------|----------|---------|
| port | Integer string | Non-numeric → error |
| ssl | "true" or "false" | Other values → error |
| insecure | "true" or "false" | Other values → error |

## Precedence Contract

```
CLI flags > config file > built-in defaults
```

### Examples

```bash
# Config file has host=prod, CLI has --host dev → uses dev
trino-super-cli --host dev-trino.example.com --query "SELECT 1"

# Config file has user=admin, CLI omits --user → uses admin from file
trino-super-cli --query "SELECT 1"

# No config file, all flags on CLI → works as before
trino-super-cli --host localhost --user admin --password secret --query "SELECT 1"
```

## Help Text Addition

```
Configuration:
  --config STRING   Path to config properties file
                    (default: ~/.config/trino-super-cli/config.properties)

Config File:
  Properties file in key=value format. Lines starting with # are comments.
  Supported keys: host, port, ssl, insecure, catalog, schema,
                  user, password, format
  CLI flags override config file values.
```
