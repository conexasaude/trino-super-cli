package oauth2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestBuildAuthURL_ContainsPKCEParams(t *testing.T) {
	pkce := &PKCEChallenge{
		CodeVerifier:  "verifier",
		CodeChallenge: "challenge",
		Method:        "S256",
	}
	authURL, err := buildAuthURL("https://auth.example.com", "client123", "http://127.0.0.1:9999/callback", "openid", pkce)
	if err != nil {
		t.Fatalf("buildAuthURL: %v", err)
	}

	u, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse URL: %v", err)
	}
	q := u.Query()

	cases := map[string]string{
		"response_type":         "code",
		"client_id":             "client123",
		"redirect_uri":          "http://127.0.0.1:9999/callback",
		"code_challenge":        "challenge",
		"code_challenge_method": "S256",
		"scope":                 "openid",
	}
	for k, want := range cases {
		if got := q.Get(k); got != want {
			t.Errorf("param %q = %q, want %q", k, got, want)
		}
	}
}

func TestExchangeCode_Success(t *testing.T) {
	tokResp := TokenResponse{
		AccessToken:  "accessabc",
		TokenType:    "bearer",
		RefreshToken: "refreshxyz",
		ExpiresIn:    3600,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if r.FormValue("grant_type") != "authorization_code" {
			t.Errorf("grant_type = %q", r.FormValue("grant_type"))
		}
		if r.FormValue("code") != "authcode123" {
			t.Errorf("code = %q", r.FormValue("code"))
		}
		if r.FormValue("code_verifier") == "" {
			t.Error("code_verifier must not be empty")
		}
		json.NewEncoder(w).Encode(tokResp) //nolint:errcheck
	}))
	defer server.Close()

	tok, err := exchangeCode(server.URL, "client123", "authcode123", "http://127.0.0.1:9/callback", "verifier123")
	if err != nil {
		t.Fatalf("exchangeCode: %v", err)
	}
	if tok.AccessToken != "accessabc" {
		t.Errorf("access_token = %q", tok.AccessToken)
	}
	if tok.TokenType != "Bearer" {
		t.Errorf("token_type = %q, want Bearer", tok.TokenType)
	}
}

func TestExchangeCode_TokenEndpointError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{ //nolint:errcheck
			"error":             "invalid_grant",
			"error_description": "The authorization code is invalid",
		})
	}))
	defer server.Close()

	_, err := exchangeCode(server.URL, "client", "badcode", "http://127.0.0.1:9/cb", "v")
	if err == nil {
		t.Fatal("expected error from bad token endpoint response")
	}
	if !strings.Contains(err.Error(), "invalid_grant") {
		t.Errorf("error should mention error code, got: %v", err)
	}
}
