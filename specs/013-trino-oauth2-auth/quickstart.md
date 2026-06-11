# Quickstart: Trino OAuth2 Authentication

## Interactive (Browser) Login

```bash
# One-time: configure your cluster
cat >> ~/.config/trino-super-cli/config.properties <<EOF
host=trino.example.com
port=443
ssl=true
auth.type=oauth2
EOF

# Run any command — browser opens automatically on first use
trino-super-cli --query "SELECT 1"
# Browser opens → log in → query executes

# Subsequent runs reuse the cached token silently
trino-super-cli --action list-catalogs
```

## Headless / SSH / CI Environment

```bash
# Same config as above, but running in a headless environment:
trino-super-cli --query "SELECT 1"

# Output to stderr:
# Open the following URL in your browser to authenticate:
# https://auth.example.com/device?user_code=ABCD-1234
# Code: ABCD-1234
# Waiting for authentication... (expires in 300s)

# After login on another device, the CLI proceeds automatically.
```

## Force Re-authentication

```bash
# Discard cached token and start fresh
trino-super-cli --reauth --query "SELECT 1"
```

## CLI Flag Override

```bash
# Use OAuth2 without a config file entry
trino-super-cli --host trino.example.com --port 443 --ssl \
  --auth-type oauth2 --query "SELECT 1"
```

## Environment Variables (CI/CD)

```bash
export TRINO_HOST=trino.example.com
export TRINO_AUTH_TYPE=oauth2
export TRINO_OAUTH2_SERVER_URL=https://auth.example.com

trino-super-cli --query "SELECT count(*) FROM hive.default.events"
```

## Token Cache Location

Tokens are cached per cluster at:
```
~/.config/trino-super-cli/tokens/<host>-<port>.json
```

To clear all cached tokens:
```bash
rm ~/.config/trino-super-cli/tokens/*.json
```

## Troubleshooting

| Symptom | Likely cause | Fix |
|---|---|---|
| Browser doesn't open | No display / headless session | Device flow printed to stderr — open URL on another device |
| `Error: OAuth2 authentication timed out` | Device code expired | Re-run the command |
| `Error: TLS certificate verification failed` | Self-signed cert on auth server | Trust the cert at OS level (`update-ca-certificates` on Linux) |
| `Error: missing required OAuth2 config` | `auth.type=oauth2` set but no server URL | Set `oauth2.authorization-server-url` or let Trino advertise it |
| Browser opens but CLI hangs | Redirect URI port conflict | Re-run; CLI picks a new available port each time |
