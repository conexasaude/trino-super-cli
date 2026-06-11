# CLI Contract: OAuth2 Flags and Config Keys

## New Flags

| Flag | Type | Default | Description |
|---|---|---|---|
| `--auth-type` | string | `""` (none) | Authentication type. Accepted values: `oauth2`. Absence means existing basic-auth / no-auth behavior. |
| `--reauth` | bool | false | Discard cached OAuth2 token and force a fresh authentication flow. No-op when `--auth-type` is not `oauth2`. |

## New Config File Keys (`~/.config/trino-super-cli/config.properties`)

| Key | Type | Default | Description |
|---|---|---|---|
| `auth.type` | string | `""` | Set to `oauth2` to activate OAuth2 mode. Overridden by `--auth-type` flag. |
| `oauth2.client-id` | string | `""` | OAuth2 client ID. Optional if the Trino server advertises it via 401 challenge. |
| `oauth2.scopes` | string | `""` | Space-separated OAuth2 scopes to request. Optional. |
| `oauth2.authorization-server-url` | string | `""` | Authorization server base URL. Optional if discovered from Trino 401 challenge. |

## New Environment Variables

| Variable | Overrides | Description |
|---|---|---|
| `TRINO_AUTH_TYPE` | `auth.type` | Set to `oauth2` to activate OAuth2 mode. |
| `TRINO_OAUTH2_CLIENT_ID` | `oauth2.client-id` | OAuth2 client ID. |
| `TRINO_OAUTH2_SCOPES` | `oauth2.scopes` | Space-separated scopes. |
| `TRINO_OAUTH2_SERVER_URL` | `oauth2.authorization-server-url` | Authorization server base URL. |

## Precedence (unchanged rule)

CLI flags > environment variables > config file values > built-in defaults

## Exit Codes (OAuth2-specific)

| Code | Condition |
|---|---|
| `0` | Success |
| `1` | Auth failed (bad credentials, timeout, 401 after retry) |
| `2` | Usage error (missing required config, invalid `--auth-type` value) |

## Unchanged Behavior

- All existing flags, config keys, and environment variables are unaffected.
- `--user` and `--password` are not required when `--auth-type oauth2` is active.
- Basic auth (`--user` + `--password`) continues to work when `--auth-type` is not set.
