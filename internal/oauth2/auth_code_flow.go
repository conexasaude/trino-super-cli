package oauth2

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const authCodeTimeout = 120 * time.Second

// RunAuthCodeFlow executes the OAuth2 Authorization Code flow with PKCE.
// It starts a local HTTP listener for the redirect callback, opens the browser
// to the authorization URL, waits for the user to complete login, then exchanges
// the authorization code for tokens.
func RunAuthCodeFlow(authServerURL, clientID, scopes string) (*TokenResponse, error) {
	pkce, err := NewPKCEChallenge()
	if err != nil {
		return nil, fmt.Errorf("failed to generate PKCE challenge: %w", err)
	}

	// Find an available local port for the redirect listener.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("failed to open local callback listener: %w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	redirectURI := fmt.Sprintf("http://127.0.0.1:%d/callback", port)

	// Build the authorization URL.
	authURL, err := buildAuthURL(authServerURL, clientID, redirectURI, scopes, pkce)
	if err != nil {
		listener.Close()
		return nil, err
	}

	// Channel receives the authorization code (or an error string) from the callback.
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux}

	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		errParam := r.URL.Query().Get("error")
		if errParam != "" {
			desc := r.URL.Query().Get("error_description")
			fmt.Fprintf(w, "<html><body><p>Authentication failed: %s. You may close this tab.</p></body></html>", desc)
			errCh <- fmt.Errorf("authorization server returned error: %s — %s", errParam, desc)
			return
		}
		if code == "" {
			fmt.Fprintf(w, "<html><body><p>No authorization code received. You may close this tab.</p></body></html>")
			errCh <- fmt.Errorf("no authorization code in callback")
			return
		}
		fmt.Fprintf(w, "<html><body><p>Authentication successful! You may close this tab and return to the terminal.</p></body></html>")
		codeCh <- code
	})

	go srv.Serve(listener) //nolint:errcheck

	// Open the browser.
	if err := OpenBrowser(authURL); err != nil {
		srv.Close()
		return nil, fmt.Errorf("failed to open browser: %w", err)
	}

	// Wait for callback or timeout.
	ctx, cancel := context.WithTimeout(context.Background(), authCodeTimeout)
	defer cancel()

	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		srv.Close()
		return nil, err
	case <-ctx.Done():
		srv.Close()
		return nil, fmt.Errorf("OAuth2 authentication timed out after %s — no login completed in time", authCodeTimeout)
	}
	srv.Close()

	// Exchange the authorization code for tokens.
	tokenURL := authServerURL + "/token"
	return exchangeCode(tokenURL, clientID, code, redirectURI, pkce.CodeVerifier)
}

// buildAuthURL constructs the authorization endpoint URL with PKCE and OAuth2 params.
func buildAuthURL(authServerURL, clientID, redirectURI, scopes string, pkce *PKCEChallenge) (string, error) {
	base := authServerURL + "/authorize"
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("code_challenge", pkce.CodeChallenge)
	params.Set("code_challenge_method", pkce.Method)
	if scopes != "" {
		params.Set("scope", scopes)
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("invalid authorization server URL %q: %w", authServerURL, err)
	}
	u.RawQuery = params.Encode()
	return u.String(), nil
}

// exchangeCode exchanges an authorization code for tokens at the token endpoint.
func exchangeCode(tokenURL, clientID, code, redirectURI, codeVerifier string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", redirectURI)
	data.Set("client_id", clientID)
	data.Set("code_verifier", codeVerifier)

	resp, err := http.PostForm(tokenURL, data) //nolint:noctx
	if err != nil {
		return nil, fmt.Errorf("token endpoint request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errBody) //nolint:errcheck
		desc, _ := errBody["error_description"].(string)
		errCode, _ := errBody["error"].(string)
		return nil, fmt.Errorf("token endpoint returned %d: %s — %s", resp.StatusCode, errCode, desc)
	}

	var tok TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return nil, fmt.Errorf("failed to decode token response: %w", err)
	}
	if tok.AccessToken == "" {
		return nil, fmt.Errorf("token endpoint returned empty access token")
	}

	// Normalize token type
	if tok.TokenType == "" {
		tok.TokenType = "Bearer"
	}
	tok.TokenType = strings.Title(strings.ToLower(tok.TokenType)) //nolint:staticcheck

	return &tok, nil
}
