package oauth2

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const preExpiryBuffer = 30 * time.Second

// Config holds OAuth2 settings needed by the authenticator.
type Config struct {
	ClientID               string
	Scopes                 string
	AuthorizationServerURL string
	Host                   string
	Port                   int
	Verbose                bool
}

// Authenticate returns a valid access token for the given config.
// It checks the token cache first, refreshes silently if near expiry,
// and runs the full auth flow (browser or device) when needed.
func Authenticate(cfg *Config) (string, error) {
	// Check cache first.
	cached := LoadToken(cfg.Host, cfg.Port)
	if cached != nil && !cached.IsExpired(preExpiryBuffer) {
		if cfg.Verbose {
			fmt.Fprintf(os.Stderr, "OAuth2: using cached token\n")
		}
		return cached.AccessToken, nil
	}

	// Try silent refresh if we have a refresh token.
	if cached != nil && cached.RefreshToken != "" {
		serverURL, err := cfg.resolveServerURL()
		if err == nil {
			tok, err := RefreshToken(serverURL+"/token", cfg.ClientID, cached.RefreshToken)
			if err == nil {
				ct := tok.ToCachedToken()
				if saveErr := SaveToken(cfg.Host, cfg.Port, ct); saveErr != nil && cfg.Verbose {
					fmt.Fprintf(os.Stderr, "OAuth2: warning: could not save refreshed token: %v\n", saveErr)
				}
				if cfg.Verbose {
					fmt.Fprintf(os.Stderr, "OAuth2: token refreshed silently\n")
				}
				return ct.AccessToken, nil
			}
		}
		// Refresh failed — delete stale cache and fall through to full auth.
		DeleteToken(cfg.Host, cfg.Port) //nolint:errcheck
	}

	serverURL, err := cfg.resolveServerURL()
	if err != nil {
		return "", err
	}

	// Choose flow based on browser availability.
	var tok *TokenResponse
	if BrowserAvailable() {
		tok, err = RunAuthCodeFlow(serverURL, cfg.ClientID, cfg.Scopes)
	} else {
		tok, err = RunDeviceFlow(serverURL, cfg.ClientID, cfg.Scopes, os.Stderr)
	}
	if err != nil {
		return "", err
	}

	ct := tok.ToCachedToken()
	if saveErr := SaveToken(cfg.Host, cfg.Port, ct); saveErr != nil && cfg.Verbose {
		fmt.Fprintf(os.Stderr, "OAuth2: warning: could not cache token: %v\n", saveErr)
	}

	if cfg.Verbose {
		fmt.Fprintf(os.Stderr, "OAuth2: authenticated via OAuth2\n")
	}
	return ct.AccessToken, nil
}

// NewRefresher returns a TokenRefresher closure for use with the Trino client.
// It refreshes the token and updates the cache on each call.
func NewRefresher(cfg *Config) func() (string, error) {
	return func() (string, error) {
		serverURL, err := cfg.resolveServerURL()
		if err != nil {
			return "", err
		}
		cached := LoadToken(cfg.Host, cfg.Port)
		if cached == nil || cached.RefreshToken == "" {
			return "", fmt.Errorf("no refresh token available")
		}
		tok, err := RefreshToken(serverURL+"/token", cfg.ClientID, cached.RefreshToken)
		if err != nil {
			DeleteToken(cfg.Host, cfg.Port) //nolint:errcheck
			return "", err
		}
		ct := tok.ToCachedToken()
		SaveToken(cfg.Host, cfg.Port, ct) //nolint:errcheck
		return ct.AccessToken, nil
	}
}

// resolveServerURL returns the authorization server URL from config or discovers
// it from the Trino cluster's 401 WWW-Authenticate header.
func (c *Config) resolveServerURL() (string, error) {
	if c.AuthorizationServerURL != "" {
		return strings.TrimRight(c.AuthorizationServerURL, "/"), nil
	}
	// Discover from Trino 401 challenge.
	scheme := "http"
	if c.Port == 443 {
		scheme = "https"
	}
	trinoURL := fmt.Sprintf("%s://%s:%d/v1/info", scheme, c.Host, c.Port)
	resp, err := http.Get(trinoURL) //nolint:noctx
	if err != nil {
		return "", fmt.Errorf("cannot reach Trino at %s to discover OAuth2 server: %w", trinoURL, err)
	}
	resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		wwwAuth := resp.Header.Get("WWW-Authenticate")
		if serverURL := parseServerURL(wwwAuth); serverURL != "" {
			return strings.TrimRight(serverURL, "/"), nil
		}
	}
	return "", fmt.Errorf(
		"cannot determine OAuth2 authorization server URL: Trino did not return a WWW-Authenticate header; " +
			"set oauth2.authorization-server-url in your config file or TRINO_OAUTH2_SERVER_URL environment variable",
	)
}

// parseServerURL extracts the authorization server URL from a WWW-Authenticate header value.
// Example: Bearer realm="https://auth.example.com", ...
func parseServerURL(wwwAuth string) string {
	for _, part := range strings.Split(wwwAuth, ",") {
		part = strings.TrimSpace(part)
		key, val, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"`)
		if strings.EqualFold(key, "realm") || strings.EqualFold(key, "Bearer realm") {
			return val
		}
	}
	return ""
}

// discardCloser wraps an io.Writer that doesn't need closing (used for os.Stderr).
type discardCloser struct{ io.Writer }

func (discardCloser) Close() error { return nil }
