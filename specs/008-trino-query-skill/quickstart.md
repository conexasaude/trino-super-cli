# Quickstart: Trino Query AI Agent Skill

**Feature**: 008-trino-query-skill
**Date**: 2026-04-17

## Prerequisites

1. Build the binary:
   ```bash
   make build
   ```
   This produces `bin/trino-super-cli`.

2. (Optional) Install to PATH:
   ```bash
   make install
   ```

3. (Optional) Create a config file at `~/.config/trino-super-cli/config.properties`:
   ```properties
   host=trino.example.com
   port=8080
   user=admin
   password=secret
   ssl=true
   ```

## Using the Skill

### Query a Trino Cluster

Ask the AI agent in natural language:
- "Query the top 10 customers by revenue from hive.default.customers"
- "Run SELECT COUNT(*) FROM hive.default.orders on the dev cluster"

The agent will construct and execute the appropriate `trino-super-cli` invocation.

### Discover Cluster Metadata

Ask the agent to explore the cluster:
- "What catalogs are available?"
- "List all tables in the hive.default schema"
- "Describe the structure of hive.default.users"
- "Give me a full inventory of the cluster"

### Connection Options

If no config file exists, provide connection details:
- "Connect to trino.prod.internal on port 8443 with user admin and password secret using SSL, then list all catalogs"

## Skill Location

```
.claude/skills/trino-query/SKILL.md
```

## Example Invocations (for agents)

```bash
# List catalogs
trino-super-cli --host trino.example.com --user admin --password secret --action list-catalogs --format json

# List tables in a schema
trino-super-cli --host trino.example.com --user admin --password secret --action list-tables --catalog hive --schema default --format json

# Execute a query
trino-super-cli --host trino.example.com --user admin --password secret --query "SELECT * FROM hive.default.users LIMIT 10" --format json

# Full cluster inventory
trino-super-cli --host trino.example.com --user admin --password secret --action scrape --format json
```
