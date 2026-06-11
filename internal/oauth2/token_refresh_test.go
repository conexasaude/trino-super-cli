package oauth2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRefreshToken_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.FormValue("grant_type") != "refresh_token" {
			t.Errorf("grant_type = %q", r.FormValue("grant_type"))
		}
		if r.FormValue("refresh_token") != "myrefresh" {
			t.Errorf("refresh_token = %q", r.FormValue("refresh_token"))
		}
		json.NewEncoder(w).Encode(map[string]interface{}{ //nolint:errcheck
			"access_token":  "newaccess",
			"token_type":    "Bearer",
			"refresh_token": "newrefresh",
			"expires_in":    3600,
		})
	}))
	defer server.Close()

	tok, err := RefreshToken(server.URL, "client1", "myrefresh")
	if err != nil {
		t.Fatalf("RefreshToken: %v", err)
	}
	if tok.AccessToken != "newaccess" {
		t.Errorf("access_token = %q", tok.AccessToken)
	}
	if tok.RefreshToken != "newrefresh" {
		t.Errorf("refresh_token = %q", tok.RefreshToken)
	}
}

func TestRefreshToken_ErrorReturnsRefreshError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{ //nolint:errcheck
			"error":             "invalid_grant",
			"error_description": "Refresh token expired",
		})
	}))
	defer server.Close()

	_, err := RefreshToken(server.URL, "client1", "expiredrefresh")
	if err == nil {
		t.Fatal("expected error")
	}
	if _, ok := err.(*RefreshError); !ok {
		t.Errorf("expected *RefreshError, got %T: %v", err, err)
	}
}
