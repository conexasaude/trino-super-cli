# Feature Specification: Trino OAuth2 Authentication

**Feature Branch**: `013-trino-oauth2-auth`  
**Created**: 2026-06-11  
**Status**: Draft  
**Input**: User description: "I need to add support for trino OAuth2 authentication"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Authenticate via Browser on OAuth2-Protected Cluster (Priority: P1)

A user runs a query against a Trino cluster that requires OAuth2. The CLI detects the OAuth2 requirement, opens their default browser to the authorization page, waits for the user to log in, then proceeds with the query automatically once authentication completes.

**Why this priority**: This is the primary interactive authentication flow. All other stories are fallbacks or extensions of this core path.

**Independent Test**: Can be tested by running any CLI command against an OAuth2-secured Trino cluster with a browser available. Success is the browser opening, the user completing login, and the CLI executing the command without further prompts.

**Acceptance Scenarios**:

1. **Given** a Trino cluster configured for OAuth2 and `--auth-type oauth2` selected, **When** the user runs a command, **Then** the CLI opens the default browser to the OAuth2 authorization URL and waits for login completion.
2. **Given** the user completes login in the browser, **When** the authorization server redirects with the auth code, **Then** the CLI exchanges it for an access token and proceeds with the original command transparently.
3. **Given** the user cancels or closes the browser without completing login, **Then** the CLI reports a clear timeout or cancellation error and exits cleanly.
4. **Given** a Trino cluster configured for OAuth2, **When** the user provides invalid or expired credentials in the browser, **Then** the CLI reports a clear authentication error and exits without hanging.
5. **Given** an active session where the access token has expired, **When** the CLI receives a 401 from Trino, **Then** it attempts one silent token refresh and retries; if the retry also returns 401, it exits with a clear authentication error.

---

### User Story 2 - Authenticate in Headless/Remote Environment (Priority: P2)

A user running the CLI in a headless environment (remote SSH session, CI/CD pipeline, server without a display) cannot open a browser. The CLI falls back to the Device Authorization flow, printing a URL and code the user can open on any device to complete authentication.

**Why this priority**: Critical for server-side and automated-adjacent use cases; without it, OAuth2 is completely unusable in non-desktop environments.

**Independent Test**: Can be tested by running the CLI in an environment where no browser can be opened (e.g., SSH session). The CLI should print a verification URL and code, and proceed once the user completes login on another device.

**Acceptance Scenarios**:

1. **Given** OAuth2 mode selected and no browser available, **When** the user runs a command, **Then** the CLI prints a verification URL and user code to stderr and waits for the user to complete login on another device.
2. **Given** the user completes login on another device, **When** the authorization server confirms, **Then** the CLI proceeds with the original command without further user input.
3. **Given** the Device Authorization flow times out before the user completes login, **Then** the CLI reports a clear timeout error and exits.

---

### User Story 3 - Reuse Cached Token Across Invocations (Priority: P3)

A user who authenticated in a previous CLI invocation does not need to re-authenticate on the next invocation within the token's validity window. The CLI reuses the cached token silently.

**Why this priority**: Without token caching, every CLI invocation requires a browser login, making the tool impractical for frequent use.

**Independent Test**: Can be tested by running two CLI commands back-to-back after an initial browser login. The second command should execute without opening the browser again.

**Acceptance Scenarios**:

1. **Given** a valid cached token exists, **When** the user runs a command, **Then** the CLI uses the cached token without opening a browser or printing any auth prompts.
2. **Given** a cached token has expired but a refresh token is available, **When** the user runs a command, **Then** the CLI silently refreshes the token and proceeds.
3. **Given** both the cached token and refresh token have expired, **When** the user runs a command, **Then** the CLI re-initiates the full authentication flow (browser or device flow as appropriate).
4. **Given** a cached token exists, **When** the user explicitly requests re-authentication (e.g., `--reauth` flag), **Then** the CLI discards the cached token and starts a fresh auth flow.

---

### User Story 4 - Configure OAuth2 via Config File and Environment Variables (Priority: P4)

A user stores OAuth2 configuration (authorization server URL, client ID, optional scopes) in the config file or environment variables so the CLI knows which authorization server to use without requiring flags on every invocation.

**Why this priority**: The authorization server URL and client ID must be known before any flow can start; config persistence avoids repeating these on every command.

**Independent Test**: Can be tested by writing OAuth2 server settings to the config file and running a command. The CLI should use those settings to initiate the auth flow without requiring any flags.

**Acceptance Scenarios**:

1. **Given** OAuth2 server settings written to the config file, **When** the CLI initiates OAuth2 auth, **Then** it uses those settings automatically.
2. **Given** OAuth2 settings in both config file and environment variables, **When** the CLI runs, **Then** environment variable values take precedence.
3. **Given** required OAuth2 config fields are missing, **When** OAuth2 mode is selected, **Then** the CLI reports which fields are missing with a helpful message.

---

### Edge Cases

- What happens when the OAuth2 authorization server is unreachable (network error)?
- What happens when the browser opens but the redirect back to the CLI fails (e.g., port conflict on the local callback listener)?
- What if the Trino cluster is configured for OAuth2 but the CLI is not — should the error message guide the user to configure OAuth2?
- What happens when the Device Authorization flow polling times out?
- How does the system handle scopes that are rejected by the authorization server?
- What happens when the token cache file is corrupted or has incorrect permissions?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The CLI MUST support OAuth2 Authorization Code flow, opening the user's default browser to complete interactive login when a browser is available.
- **FR-002**: The CLI MUST support OAuth2 Device Authorization flow as a fallback when no browser can be opened, printing a verification URL and user code to stderr.
- **FR-003**: Users MUST be able to select OAuth2 authentication mode via an explicit config file key (`auth.type=oauth2`) or a CLI flag (`--auth-type oauth2`); the CLI flag takes precedence over the config file value. OAuth2 mode is ONLY activated by explicit selection; OAuth2 config keys present without explicit mode selection MUST be silently ignored.
- **FR-004**: The CLI MUST cache the access token and refresh token on disk after successful authentication so subsequent invocations reuse the token without re-authenticating.
- **FR-005**: The CLI MUST silently refresh the access token using the refresh token when the cached access token has expired, without user interaction.
- **FR-006**: The CLI MUST re-initiate the full authentication flow when both the access token and refresh token have expired or are absent.
- **FR-007**: The CLI MUST support a flag (e.g., `--reauth`) to discard the cached token and force a fresh authentication flow.
- **FR-008**: On receiving a 401 from Trino during an active session, the CLI MUST attempt one silent token refresh and retry the request; if the retry also returns 401, the CLI MUST fail with a clear authentication error.
- **FR-009**: Users MUST be able to configure the OAuth2 authorization server URL and client ID in the existing config file (`~/.config/trino-super-cli/config.properties`) or via environment variables.
- **FR-010**: The CLI MUST pass the OAuth2 access token in the appropriate HTTP header when communicating with the Trino REST API.
- **FR-011**: The CLI MUST report a clear, actionable error message when OAuth2 authentication fails (cancelled login, timeout, unreachable authorization server, rejected scopes, TLS verification failure). TLS errors for the authorization server MUST always be a hard fail with no insecure bypass option.
- **FR-012**: The CLI MUST NOT log, print, or expose OAuth2 access tokens or refresh tokens in any user-visible output. On successful authentication, the CLI MUST remain silent by default; a brief confirmation message MAY be emitted to stderr only when a verbose/debug flag is active.
- **FR-013**: Existing authentication methods (basic auth, no auth) MUST continue to work unchanged when OAuth2 is not configured.
- **FR-014**: The CLI MUST validate that required OAuth2 config fields are present before initiating the auth flow and report missing fields clearly.

### Key Entities

- **OAuth2 Config**: Holds authorization server URL, client ID, and optional scopes. Loaded from config file or environment variables.
- **Access Token**: A short-lived credential obtained after user login, used to authenticate Trino API requests.
- **Refresh Token**: A longer-lived credential used to obtain a new access token without re-authenticating interactively.
- **Token Cache**: Persistent local storage for the access token and refresh token, scoped per Trino cluster/profile.
- **Device Authorization**: A URL and user code printed to stderr for headless environments; the user completes login on another device.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users complete the first-time browser-based OAuth2 login and execute their first query within 60 seconds of initiating the command.
- **SC-002**: On subsequent invocations with a valid cached token, authentication adds no perceptible delay (under 100ms overhead).
- **SC-003**: Token refresh (when only the access token has expired) adds no more than 2 seconds to total command execution time.
- **SC-004**: 100% of authentication failures produce an error message that identifies the cause (cancelled login, timeout, missing config, TLS error) without exposing tokens or secrets.
- **SC-005**: Zero regressions: all existing non-OAuth2 connection modes continue to work without modification.
- **SC-006**: Users can configure OAuth2 and complete first authentication in under 5 minutes by reading the documentation or help output.
- **SC-007**: The Device Authorization flow works correctly in a headless environment with no display or browser available.

## Clarifications

### Session 2026-06-11

- Q: How does the CLI select the OAuth2 authentication mode? → A: Both an explicit config key (`auth.type=oauth2`) and a CLI flag (`--auth-type oauth2`) are supported; the CLI flag takes precedence over the config file value.
- Q: How should the CLI handle a 401 response from the Trino server during an active session? → A: Attempt one silent token refresh and retry; if the retry also returns 401, fail with a clear authentication error.
- Q: How should the CLI handle a TLS verification failure when contacting the OAuth2 authorization server? → A: Hard fail with a clear TLS error; no insecure override for the authorization server endpoint.
- Q: What should the CLI output upon successful OAuth2 authentication? → A: Silent by default; print a confirmation message to stderr only when a verbose/debug flag is active.
- Q: When OAuth2 mode is not explicitly selected but some OAuth2 config keys are present, should the CLI attempt OAuth2 or ignore those keys? → A: OAuth2 is only activated by explicit selection; stray OAuth2 keys without `auth.type=oauth2` or `--auth-type oauth2` are silently ignored.
- Q: Which OAuth2 flow(s) should the CLI support? → A: Authorization Code flow (opens browser for interactive login) as primary, with Device Authorization flow as automatic fallback for headless/remote environments.

## Assumptions

- The CLI detects browser availability at runtime; if a browser cannot be opened, it automatically falls back to Device Authorization flow without requiring user configuration.
- Token cache is stored on disk in the user's config directory, scoped per cluster/profile to avoid cross-cluster token reuse.
- The existing config file format (`key=value` properties) will be extended with new OAuth2 keys; no new config file format is needed.
- The Trino cluster's OAuth2 setup (authorization server, client registration) is managed externally; the CLI only handles the auth flow and token lifecycle.
- The authorization server implements standard OAuth2 Authorization Code and Device Authorization flows.
- The local callback listener for Authorization Code flow uses a loopback address (127.0.0.1) on an available port; port conflicts are reported as clear errors.
- TLS verification failures for the authorization server are always a hard fail; users must resolve cert trust at the OS/system level.
