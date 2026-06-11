# Data Model: Trino OAuth2 Authentication

## Entities

### OAuth2Config

Holds the configuration needed to initiate the OAuth2 flow. Loaded from config file or environment variables; CLI flag `--auth-type oauth2` activates it.

| Field | Type | Source | Required | Notes |
|---|---|---|---|---|
| `AuthType` | string | flag / config key `auth.type` | yes (must be `"oauth2"`) | Activates OAuth2 mode |
| `ClientID` | string | config `oauth2.client-id` / env `TRINO_OAUTH2_CLIENT_ID` | conditional | Required if server does not advertise it via 401 challenge |
| `Scopes` | []string | config `oauth2.scopes` / env `TRINO_OAUTH2_SCOPES` | no | Space-separated in config/env |
| `AuthorizationServerURL` | string | config `oauth2.authorization-server-url` / env `TRINO_OAUTH2_SERVER_URL` | no | Override; discovered from 401 challenge if absent |

**Validation rules**:
- If `AuthType == "oauth2"` and neither `AuthorizationServerURL` nor a Trino 401 challenge is available, fail with a clear error naming the missing config key.
- `Scopes` defaults to empty (server uses its default scopes).

---

### TokenCache

Persisted to disk at `~/.config/trino-super-cli/tokens/<host>-<port>.json`. File permissions: `0600`.

| Field | Type | Notes |
|---|---|---|
| `AccessToken` | string | Bearer token sent to Trino |
| `RefreshToken` | string | Used to obtain a new access token; may be empty if server does not issue one |
| `Expiry` | time.Time (RFC3339) | Expiry of the access token; pre-expiry refresh triggered 30s before |
| `TokenType` | string | Always `"Bearer"` |

**Validation rules**:
- If `Expiry` is zero/missing, treat token as non-expiring (do not pre-refresh).
- If the file is corrupted or unreadable, discard it and re-authenticate (log warning to stderr in verbose mode).
- File must never be written with permissions broader than `0600`.

---

### PKCEChallenge

Ephemeral — exists only during the Authorization Code flow. Never persisted.

| Field | Type | Notes |
|---|---|---|
| `CodeVerifier` | string | 32-byte cryptographically random value, base64url-encoded |
| `CodeChallenge` | string | `BASE64URL(SHA256(CodeVerifier))` |
| `Method` | string | Always `"S256"` |

---

### DeviceAuthResponse

Received from the authorization server during Device Authorization flow. Held in memory until flow completes or times out.

| Field | Type | Notes |
|---|---|---|
| `DeviceCode` | string | Sent in polling requests |
| `UserCode` | string | Displayed to user |
| `VerificationURI` | string | Printed to stderr for user to open |
| `VerificationURIComplete` | string | Optional; full URI with user code embedded |
| `ExpiresIn` | int | Seconds until device code expires |
| `Interval` | int | Minimum seconds between polling requests (default 5) |

---

### TokenResponse

Received from the token endpoint after successful code exchange or device flow poll. Used to populate `TokenCache`.

| Field | Type | Notes |
|---|---|---|
| `AccessToken` | string | |
| `TokenType` | string | |
| `RefreshToken` | string | May be absent |
| `ExpiresIn` | int | Seconds; used to compute `Expiry` = now + ExpiresIn |
| `Scope` | string | Granted scopes (informational) |

---

## State Transitions: Auth Flow

```
[No cached token / expired refresh token]
        │
        ▼
  Browser available? ──yes──► Authorization Code Flow (PKCE)
        │                              │
       no                             │
        │                             │
        ▼                             │
  Device Authorization Flow           │
        │                             │
        └──────────────┬──────────────┘
                       ▼
              Tokens received
                       │
                       ▼
              Write TokenCache (0600)
                       │
                       ▼
          [Token valid / pre-expiry refresh]
                       │
              access token near expiry?
                      yes
                       │
                       ▼
              Refresh Token Flow ──fail──► Re-initiate full flow
                       │
                      ok
                       ▼
          [Active session — token attached to Trino requests]
                       │
              Trino returns 401?
                      yes
                       │
                       ▼
              One-time silent refresh & retry ──fail──► Error exit
```

## Token Cache File Layout

```
~/.config/trino-super-cli/
└── tokens/
    ├── localhost-8080.json
    ├── trino.prod.example.com-443.json
    └── ...
```

Each file: `{"access_token":"...","refresh_token":"...","expiry":"2026-06-11T14:00:00Z","token_type":"Bearer"}`
