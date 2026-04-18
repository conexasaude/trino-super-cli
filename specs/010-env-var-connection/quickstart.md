# Quickstart: Environment Variable Connection Configuration

**Branch**: `010-env-var-connection` | **Date**: 2026-04-17

## Overview

This feature adds two capabilities to trino-super-cli:
1. **TRINO_* environment variables** for all connection parameters
2. **${VAR} expansion** in config.properties files

## Environment Variables

Set connection parameters via environment variables instead of CLI flags:

```bash
# Required
export TRINO_HOST=trino.example.com
export TRINO_USER=admin
export TRINO_PASSWORD=secret

# Optional
export TRINO_PORT=8080
export TRINO_SSL=true
export TRINO_INSECURE=false
export TRINO_CATALOG=hive
export TRINO_SCHEMA=default
export TRINO_FORMAT=json

# Now run without any connection flags
trino-super-cli --query "SELECT 1"
trino-super-cli --action list-catalogs
```

## Config File Variable Expansion

Use `${VAR}` in config.properties to reference environment variables:

```properties
# ~/.config/trino-super-cli/config.properties
host=${TRINO_HOST}
user=${TRINO_USER}
password=${TRINO_PASSWORD}
port=8080
ssl=true
catalog=hive
schema=default
```

This allows sharing a single config template across environments.

## Precedence

CLI flags > environment variables > config file > defaults:

```bash
# CLI flag overrides everything
trino-super-cli --host override.example.com --query "SELECT 1"

# Env var overrides config file
TRINO_HOST=env-host trino-super-cli --query "SELECT 1"

# Config file provides defaults when no env vars or flags
trino-super-cli --query "SELECT 1"
```

## Error Messages

When required configuration is missing, the tool suggests both options:

```
Error: missing required configuration: --host (or TRINO_HOST), --user (or TRINO_USER), --password (or TRINO_PASSWORD)
```
