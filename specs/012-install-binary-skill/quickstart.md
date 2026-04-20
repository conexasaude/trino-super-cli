# Quickstart: Binary Install Skill

**Branch**: `012-install-binary-skill` | **Date**: 2026-04-20

## Zero-Setup (Automatic)

Just use the trino-query skill — if the binary isn't built yet, it will be built automatically:

```
/trino-query --host trino.example.com --user admin --password secret --query "SELECT 1"
```

If the binary is missing, the skill builds it from source and then runs the query. No extra steps needed.

## Explicit Install (Local)

Build the binary to `./bin/trino-super-cli`:

```
/install-binary
```

## Explicit Install (Global)

Build and install to `/usr/local/bin/trino-super-cli`:

```
/install-binary --global
```

## Cross-Platform Build

```
/install-binary --platform linux
/install-binary --platform windows
/install-binary --platform all
```

## Verify Installation

```
./bin/trino-super-cli --version
```

## Prerequisites

- Go 1.25.0+ installed and on PATH
- Repository cloned with source code available
