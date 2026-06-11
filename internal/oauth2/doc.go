// Package oauth2 implements OAuth2 authentication for the Trino CLI.
// It supports the Authorization Code flow (browser-based) and the
// Device Authorization flow (headless fallback, RFC 8628), with
// per-cluster token caching and silent token refresh.
package oauth2
