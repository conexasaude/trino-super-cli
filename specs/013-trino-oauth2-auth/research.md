# Research: Trino OAuth2 Authentication

## 1. Trino OAuth2 Protocol

**Decision**: Trino's REST API uses OAuth2 via a challenge-response handshake. When the server requires OAuth2, it responds to the first unauthenticated request with `HTTP 401` and a `WWW-Authenticate: Bearer` header containing the authorization server URL and (optionally) a `resource_metadata` or `client_id` hint. The client initiates the appropriate OAuth2 flow against that URL and then retries with `Authorization: Bearer <token>`.

**Rationale**: The Trino server advertises its OAuth2 configuration dynamically. The CLI should not hard-code authorization server URLs — it discovers them from the 401 challenge. This matches how the official Trino CLI and JDBC driver work.

**Alternatives considered**: Pre-configuring the authorization server URL statically (via config file) — still required as a fallback/override since not all clusters advertise it correctly.

---

## 2. OAuth2 Authorization Code Flow for CLIs

**Decision**: The Authorization Code flow for a CLI uses a local HTTP listener on `127.0.0.1:<available-port>` as the redirect URI. The CLI:
1. Opens the system browser to the authorization URL (with `redirect_uri=http://127.0.0.1:<port>/callback`).
2. Listens on that port for the callback containing the authorization code.
3. Exchanges the code for tokens via the token endpoint.
4. Closes the listener.

**Rationale**: This is the standard PKCE-based Auth Code flow for native apps (RFC 8252 — OAuth 2.0 for Native Apps). PKCE (`code_challenge`/`code_verifier`) must be used to protect the auth code exchange even without a client secret.

**Alternatives considered**: Implicit flow — deprecated and insecure. Client Credentials — does not authenticate a human user, which is the stated requirement.

---

## 3. Device Authorization Flow (Headless Fallback)

**Decision**: When no browser is available (detected by attempting `xdg-open`/`open`/`start` and checking for a display environment), fall back to RFC 8628 Device Authorization flow:
1. POST to the device authorization endpoint to get `device_code`, `user_code`, `verification_uri`, `interval`, `expires_in`.
2. Print `verification_uri` and `user_code` to stderr.
3. Poll the token endpoint with `grant_type=urn:ietf:params:oauth2:grant-type:device_code` at `interval` seconds until success or expiry.

**Rationale**: RFC 8628 is the standard for input-constrained devices and CLI tools running in headless environments (CI, SSH, containers). It is the same mechanism used by the GitHub CLI and Google Cloud SDK for device login.

**Alternatives considered**: Print-the-URL approach without polling — requires the user to manually copy the token back into the CLI, which is worse UX.

---

## 4. Token Caching

**Decision**: Tokens are cached in `~/.config/trino-super-cli/tokens/<host>-<port>.json` as a JSON file containing `access_token`, `refresh_token`, `expiry` (RFC3339). File permissions set to `0600`.

**Rationale**: Scoping cache per host+port avoids cross-cluster token reuse. JSON is easily readable for debugging. `0600` permissions prevent other users from reading tokens on multi-user systems.

**Alternatives considered**: A single shared token file — insecure if multiple clusters are used. In-memory only — forces browser login on every invocation (unacceptable per SC-001).

---

## 5. Token Refresh

**Decision**: Before each request, check if the cached access token's expiry is within 30 seconds. If so, use the refresh token to obtain a new access token silently via `grant_type=refresh_token`. If refresh fails (expired refresh token, revoked), delete the cache entry and re-initiate the full auth flow.

**Rationale**: 30-second pre-expiry buffer prevents mid-request token expiry. Silent refresh is invisible to the user (SC-002). Automatic re-auth on refresh failure avoids confusing 401 errors.

**Alternatives considered**: Only refresh on 401 from Trino — adds a round-trip penalty and more complex retry logic in the Trino client.

---

## 6. Browser Detection

**Decision**: Attempt to open the browser using:
- Linux: `xdg-open` (checks `DISPLAY` or `WAYLAND_DISPLAY` env vars first)
- macOS: `open`
- Windows: `start`

If the command fails or no display environment variable is set on Linux, fall back to Device Authorization flow.

**Rationale**: Standard cross-platform approach. Checking display env vars on Linux prevents attempting to open a browser in SSH/headless sessions where `xdg-open` would fail silently or hang.

**Alternatives considered**: Always use Device Authorization flow for simplicity — worse UX for desktop users who have a browser available.

---

## 7. PKCE Implementation

**Decision**: Generate a cryptographically random 32-byte `code_verifier` (base64url-encoded, no padding), compute `code_challenge = BASE64URL(SHA256(code_verifier))`, send `code_challenge_method=S256` in the authorization request.

**Rationale**: PKCE is mandatory for public clients (no client secret) per current OAuth2 security best practices (RFC 7636). The Go standard library provides `crypto/rand` and `crypto/sha256` — no external dependency needed.

---

## 8. Go Standard Library Sufficiency

**Decision**: Implement entirely with the Go standard library:
- `net/http`: HTTP server (local callback listener) and client (token requests)
- `crypto/rand`, `crypto/sha256`: PKCE
- `encoding/json`: token cache serialization
- `os/exec`: browser opening
- `net`: finding available local port

**Rationale**: Constitution principle I (Simplicity First) requires avoiding external dependencies unless the standard library is insufficient. All required OAuth2 operations are achievable with stdlib. No OAuth2 library needed.

**Alternatives considered**: `golang.org/x/oauth2` — well-maintained but adds an external dependency for functionality achievable with stdlib. The package also does not support the Device Authorization flow detection/fallback logic we need without significant wrapping anyway.
