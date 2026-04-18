# Contract: Environment Variable Configuration

**Branch**: `010-env-var-connection` | **Date**: 2026-04-17

## CLI Contract

### Input: Environment Variables

| Variable | Type | Required | Description |
|----------|------|----------|-------------|
| TRINO_HOST | string | Yes* | Trino server hostname |
| TRINO_USER | string | Yes* | Username for authentication |
| TRINO_PASSWORD | string | Yes* | Password for authentication |
| TRINO_PORT | int | No | Trino server port (default: 8080) |
| TRINO_SSL | bool | No | Use HTTPS (default: false) |
| TRINO_INSECURE | bool | No | Skip TLS verification (default: false) |
| TRINO_CATALOG | string | No | Session catalog |
| TRINO_SCHEMA | string | No | Session schema |
| TRINO_FORMAT | string | No | Output format: "json" or "table" |

*Required only if not provided via CLI flag or config file.

### Input: Config File Variable Expansion

Syntax: `${ENVIRONMENT_VARIABLE_NAME}` in any config.properties value.

Example config.properties:
```properties
host=${TRINO_HOST}
user=${TRINO_USER}
password=${TRINO_PASSWORD}
port=${TRINO_PORT}
```

### Output: Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Runtime error (connection, query, action failure) |
| 2 | Usage error (missing config, invalid values) |

### Output: Error Messages

Missing required configuration:
```
Error: missing required configuration: --host (or TRINO_HOST), --user (or TRINO_USER), --password (or TRINO_PASSWORD)
Hint: Run 'trino-super-cli --help' for usage information
```

Invalid env var value:
```
Error: invalid port value from TRINO_PORT: "abc"
Error: invalid ssl value from TRINO_SSL: "yes" (must be true or false)
```

### Precedence Contract

For any configuration field, the resolved value is determined by:

1. If the CLI flag was explicitly set → use flag value
2. Else if the TRINO_* environment variable is set and non-empty → use env value
3. Else if the config file value is set (after ${VAR} expansion) → use file value
4. Else → use built-in default

This contract is stable across minor versions.
