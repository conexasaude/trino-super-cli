# Tasks: Trino OAuth2 Authentication

**Input**: Design documents from `specs/013-trino-oauth2-auth/`
**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/cli-flags.md ✅, quickstart.md ✅

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1–US4)
- Exact file paths included in all descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create the `internal/oauth2/` package skeleton and token cache directory structure

- [X] T001 Create `internal/oauth2/` package directory with empty placeholder `doc.go`
- [X] T002 Create `~/.config/trino-super-cli/tokens/` directory handling in `internal/oauth2/token_cache.go` (mkdir with 0700 permissions on first write)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core building blocks shared by all user stories — PKCE generation, token cache I/O, config struct extension, and Trino client Bearer support

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 [P] Implement PKCE code_verifier and code_challenge generation in `internal/oauth2/pkce.go` (32-byte crypto/rand verifier, S256 challenge)
- [X] T004 [P] Implement PKCE unit tests in `internal/oauth2/pkce_test.go` (verifier length, challenge determinism, base64url encoding)
- [X] T005 [P] Implement TokenCache read/write/delete in `internal/oauth2/token_cache.go` (path: `~/.config/trino-super-cli/tokens/<host>-<port>.json`, 0600 permissions, JSON serialization of AccessToken/RefreshToken/Expiry/TokenType)
- [X] T006 [P] Implement token_cache unit tests in `internal/oauth2/token_cache_test.go` (write/read roundtrip, missing file returns nil, corrupted file returns nil+warn, permissions check)
- [X] T007 Extend `internal/config/config.go`: add `OAuth2Config` struct (AuthType, ClientID, Scopes, AuthorizationServerURL) embedded in `Config`; add `--auth-type` and `--reauth` flag parsing in `ParseFlags`
- [X] T008 Extend `internal/config/config.go`: add `MergeFromEnv` handling for `TRINO_AUTH_TYPE`, `TRINO_OAUTH2_CLIENT_ID`, `TRINO_OAUTH2_SCOPES`, `TRINO_OAUTH2_SERVER_URL` following existing precedence pattern
- [X] T009 Extend `internal/config/config.go`: add `MergeFromFile` handling for `auth.type`, `oauth2.client-id`, `oauth2.scopes`, `oauth2.authorization-server-url` config keys
- [X] T010 Update `internal/config/config.go` `Validate()`: skip `--user`/`--password` requirement when `auth.type=oauth2`; validate `--auth-type` accepts only `""` or `"oauth2"`
- [X] T011 Add config unit tests in `internal/config/config_test.go` covering: OAuth2 flag parsing, env var merge, file merge, Validate skips user/password for oauth2
- [X] T012 Add Bearer token field to `internal/trino/client.go` `Client` struct; update `NewClient` signature to accept optional `accessToken string`; update `setHeaders` to use `Authorization: Bearer <token>` when token is non-empty (replacing Basic auth)
- [X] T013 Add 401-retry hook to `internal/trino/client.go` `Execute()`: on first 401, call a `TokenRefresher` interface method, update client's token, retry once; if second 401, return `AuthError`
- [X] T014 Add Trino client unit tests in `internal/trino/client_test.go` covering: Bearer header sent when token set, Basic auth sent when no token, 401 triggers retry callback, second 401 returns AuthError

**Checkpoint**: Foundation ready — package structure, PKCE, token cache, config extension, and Trino client Bearer support all complete

---

## Phase 3: User Story 1 — Browser-Based Authorization Code Flow (Priority: P1) 🎯 MVP

**Goal**: User runs a command, browser opens to the OAuth2 login page, user logs in, CLI proceeds with the original command

**Independent Test**: Run `trino-super-cli --auth-type oauth2 --host <oauth2-cluster> --query "SELECT 1"` — browser should open, after login query result appears

- [X] T015 [P] [US1] Implement browser detection in `internal/oauth2/browser.go`: check `DISPLAY`/`WAYLAND_DISPLAY` on Linux, attempt `xdg-open`/`open`/`start` per OS; return bool `BrowserAvailable()` and `OpenBrowser(url string) error`
- [X] T016 [P] [US1] Implement browser detection unit tests in `internal/oauth2/browser_test.go` (mock exec, Linux headless detection via env var absence)
- [X] T017 [US1] Implement Authorization Code flow in `internal/oauth2/auth_code_flow.go`: find available local port, start `net/http` listener on `127.0.0.1:<port>`, build authorization URL with PKCE params + `redirect_uri`, open browser, wait for callback with auth code, exchange code for tokens via token endpoint POST, return `TokenResponse`
- [X] T018 [US1] Implement auth_code_flow unit tests in `internal/oauth2/auth_code_flow_test.go` (mock token endpoint HTTP server, verify PKCE params in authorization URL, verify code exchange request body, timeout when no callback received)
- [X] T019 [US1] Implement `Authenticate()` in `internal/oauth2/authenticator.go`: check token cache (return cached token if valid, pre-expiry refresh if within 30s of expiry); if no valid token and browser available → Auth Code flow; write result to token cache; return access token string
- [X] T020 [US1] Wire OAuth2 authentication into `main.go`: after config merge/validate, if `cfg.AuthType == "oauth2"` call `oauth2.Authenticate(cfg)`, pass resulting access token to `trino.NewClient`; handle `--reauth` by deleting cache before calling `Authenticate`
- [X] T021 [US1] Update `printHelp()` in `main.go` to document `--auth-type` and `--reauth` flags with examples

**Checkpoint**: User Story 1 fully functional — browser-based OAuth2 login works end-to-end

---

## Phase 4: User Story 2 — Headless / Device Authorization Flow Fallback (Priority: P2)

**Goal**: When no browser is available, CLI prints verification URL + user code; user logs in on another device; CLI proceeds automatically

**Independent Test**: Run CLI in SSH session (no `DISPLAY`) with `--auth-type oauth2` — CLI must print URL+code to stderr and poll until login completes or times out

- [X] T022 [US2] Implement Device Authorization flow in `internal/oauth2/device_flow.go`: POST to device authorization endpoint, parse `device_code`/`user_code`/`verification_uri`/`interval`/`expires_in`, print URL+code to stderr, poll token endpoint at `interval` seconds with `grant_type=urn:ietf:params:oauth2:grant-type:device_code` until success or expiry; return `TokenResponse`
- [X] T023 [US2] Implement device_flow unit tests in `internal/oauth2/device_flow_test.go` (mock device auth endpoint, mock token polling endpoint with pending→success sequence, timeout when expires_in exceeded)
- [X] T024 [US2] Update `internal/oauth2/authenticator.go` `Authenticate()`: when no browser available → use Device Authorization flow instead of Auth Code flow (all other logic identical)

**Checkpoint**: User Stories 1 AND 2 complete — both interactive and headless OAuth2 flows work

---

## Phase 5: User Story 3 — Token Reuse Across Invocations (Priority: P3)

**Goal**: Subsequent CLI invocations reuse cached token silently; silent refresh when access token near expiry; re-auth when refresh token also expired

**Independent Test**: After initial browser login, run two commands back-to-back — second command must execute without opening browser (verify via verbose mode showing "using cached token")

- [X] T025 [P] [US3] Implement token refresh in `internal/oauth2/token_refresh.go`: POST to token endpoint with `grant_type=refresh_token`, return new `TokenResponse`; on error return typed `RefreshError`
- [X] T026 [P] [US3] Implement token_refresh unit tests in `internal/oauth2/token_refresh_test.go` (mock token endpoint, success path, error path returns RefreshError)
- [X] T027 [US3] Update `internal/oauth2/authenticator.go` `Authenticate()`: add pre-expiry check (30s buffer) before calling any flow — if token exists and expiry within 30s, call token refresh silently; if refresh fails, delete cache and proceed to full flow; verbose-mode log "refreshed token silently" to stderr
- [X] T028 [US3] Add token cache lifecycle tests in `internal/oauth2/token_cache_test.go`: expired token triggers re-auth path, near-expiry triggers refresh path, `--reauth` deletes cache entry

**Checkpoint**: Token caching and refresh fully functional — no redundant browser logins

---

## Phase 6: User Story 4 — Config File & Environment Variable Configuration (Priority: P4)

**Goal**: Users configure OAuth2 server settings in config file or env vars; no flags required on every invocation; env vars override config file values

**Independent Test**: Write `auth.type=oauth2` and `oauth2.authorization-server-url=...` to config file; run CLI without `--auth-type` flag — OAuth2 flow should initiate

- [X] T029 [P] [US4] Add config file merge tests in `internal/config/config_merge_test.go` for all four new OAuth2 keys: auth.type, oauth2.client-id, oauth2.scopes, oauth2.authorization-server-url (file values applied when flags not set)
- [X] T030 [P] [US4] Add environment variable merge tests in `internal/config/config_test.go` for TRINO_AUTH_TYPE, TRINO_OAUTH2_CLIENT_ID, TRINO_OAUTH2_SCOPES, TRINO_OAUTH2_SERVER_URL (env takes precedence over file)
- [X] T031 [US4] Update `internal/oauth2/authenticator.go`: use `cfg.OAuth2Config.AuthorizationServerURL` when set; fall back to discovering server URL from Trino 401 `WWW-Authenticate: Bearer` response header when not configured

**Checkpoint**: All four user stories complete — full OAuth2 feature operational

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Error messages, security hardening, help text, and regression protection

- [ ] T032 [P] Audit all OAuth2 error paths in `internal/oauth2/` and `main.go`: ensure every error message names the cause (cancelled, timeout, TLS failure, missing config) and never exposes token values or client secrets
- [ ] T033 [P] Add TLS hard-fail test in `internal/oauth2/auth_code_flow_test.go` and `device_flow_test.go`: mock auth server with self-signed cert returns TLS error; verify CLI exits with clear error and no insecure bypass attempted
- [X] T034 [P] Add verbose-mode stderr output in `internal/oauth2/authenticator.go`: print "Authenticated via OAuth2" to stderr only when `--verbose` or equivalent debug flag is active; never print token values
- [ ] T035 Update `README.md` OAuth2 section (or add one) with config file example, env var example, and `--reauth` usage matching `quickstart.md`
- [X] T036 Run full regression test `go test ./...` and verify all pre-existing tests still pass with no modification to non-OAuth2 code paths
- [ ] T037 Validate quickstart.md scenarios manually: browser flow, headless device flow, `--reauth`, config file, env var override

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: Depends on Phase 1 — **BLOCKS all user stories**
- **User Story Phases (3–6)**: All depend on Phase 2 completion; can proceed in priority order or in parallel
- **Polish (Phase 7)**: Depends on all user story phases complete

### User Story Dependencies

- **US1 (P1)**: After Phase 2 — no story dependencies
- **US2 (P2)**: After Phase 2 — uses same `Authenticate()` entry point as US1; T024 updates authenticator
- **US3 (P3)**: After Phase 2 — T027/T028 extend `Authenticate()` with cache/refresh logic; logically builds on US1/US2 but the authenticator integration point is the same
- **US4 (P4)**: After Phase 2 — config/env wiring is independent; T031 extends authenticator discovery

### Within Each User Story

- PKCE and token cache (Phase 2) before any flow implementation
- Browser detection (T015) before Auth Code flow (T017)
- Auth Code flow (T017) before `Authenticate()` orchestration (T019)
- Token refresh (T025) before updated `Authenticate()` pre-expiry logic (T027)

### Parallel Opportunities

- T003, T004, T005, T006 (Phase 2) — all different files, run in parallel
- T007–T011 (config extension) — sequential within config.go, but parallel to T003–T006
- T015, T016 (browser detection) parallel to each other
- T025, T026 (token refresh) parallel to each other
- T029, T030 (config tests) parallel to each other
- T032, T033, T034 (polish) parallel to each other

---

## Parallel Example: Phase 2 (Foundational)

```bash
# These four tasks touch different files — run in parallel:
Task T003: internal/oauth2/pkce.go
Task T004: internal/oauth2/pkce_test.go
Task T005: internal/oauth2/token_cache.go
Task T006: internal/oauth2/token_cache_test.go

# Then sequentially (same file):
Task T007: config.go — add OAuth2Config + flags
Task T008: config.go — MergeFromEnv OAuth2 keys
Task T009: config.go — MergeFromFile OAuth2 keys
Task T010: config.go — Validate() update
```

## Parallel Example: User Story 1

```bash
# Browser detection (different files — parallel):
Task T015: internal/oauth2/browser.go
Task T016: internal/oauth2/browser_test.go

# Then Auth Code flow (depends on PKCE from Phase 2):
Task T017: internal/oauth2/auth_code_flow.go
Task T018: internal/oauth2/auth_code_flow_test.go

# Then orchestration (depends on T017):
Task T019: internal/oauth2/authenticator.go
Task T020: main.go wiring
Task T021: main.go help text
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (**CRITICAL**)
3. Complete Phase 3: User Story 1 (browser-based Auth Code flow)
4. **STOP and VALIDATE**: `trino-super-cli --auth-type oauth2 --host <cluster> --query "SELECT 1"` — browser opens, query succeeds
5. Ship MVP

### Incremental Delivery

1. Phase 1 + 2 → Foundation ready
2. Phase 3 → Browser OAuth2 login works (MVP)
3. Phase 4 → Headless/CI environments supported
4. Phase 5 → Token caching eliminates per-invocation login
5. Phase 6 → Config file / env var ergonomics
6. Phase 7 → Polish and hardening

### Parallel Team Strategy

1. Team completes Phase 1 + 2 together
2. Once Phase 2 is done:
   - Developer A: US1 (browser flow) → US2 (device flow)
   - Developer B: US3 (token refresh) → US4 (config/env)
3. Phase 7 after all stories merged

---

## Notes

- `[P]` tasks touch different files — safe to parallelize
- `[Story]` label maps each task to its user story for traceability
- Token values must never appear in any output — verified in T032
- TLS hard-fail behavior verified in T033 (no insecure bypass)
- `go test ./...` must pass with zero regressions (T036)
- All new files in `internal/oauth2/` — no existing package modified except `config.go`, `client.go`, `main.go`
