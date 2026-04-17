# Quickstart: Trino Config File

## Setup Config File

Create the default config directory and file:

```bash
mkdir -p ~/.config/trino-super-cli
cat > ~/.config/trino-super-cli/config.properties << 'EOF'
# Trino connection settings
host=localhost
port=8080
user=admin
password=secret
EOF
```

## Use It

```bash
# No more --host, --user, --password needed!
trino-super-cli --query "SELECT 1"
```

Expected output:
```json
[{"_col0": 1}]
```

## With SSL

```properties
# ~/.config/trino-super-cli/config.properties
host=trino.example.com
port=443
ssl=true
user=admin
password=secret
catalog=hive
schema=default
```

```bash
trino-super-cli --query "SHOW TABLES"
```

## Override with Flags

```bash
# Config has host=prod, override for dev
trino-super-cli --host dev-trino.local --query "SELECT 1"

# Config has user=admin, override for readonly
trino-super-cli --user readonly --password reader-pass --query "SELECT 1"
```

## Custom Config Path

```bash
# Project-specific config
trino-super-cli --config ./trino-dev.properties --query "SELECT 1"
```

## Self-Signed Certs

```properties
host=trino-dev.local
ssl=true
insecure=true
user=admin
password=dev-password
```

## Stdin Still Works

```bash
echo "SELECT version()" | trino-super-cli
```

## Help

```bash
trino-super-cli --help
```

## Error Example

```bash
# Malformed config file
echo "bad line without equals" > ~/.config/trino-super-cli/config.properties
trino-super-cli --query "SELECT 1"
# Output: Error: malformed config line in ~/.config/trino-super-cli/config.properties:2: "bad line without equals"
```
