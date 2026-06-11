package oauth2

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestDeviceCode_Success(t *testing.T) {
	dr := deviceAuthResponse{
		DeviceCode:      "devcode123",
		UserCode:        "ABCD-1234",
		VerificationURI: "https://auth.example.com/device",
		ExpiresIn:       300,
		Interval:        5,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.FormValue("client_id") != "client1" {
			t.Errorf("client_id = %q", r.FormValue("client_id"))
		}
		json.NewEncoder(w).Encode(dr) //nolint:errcheck
	}))
	defer server.Close()

	resp, err := requestDeviceCode(server.URL, "client1", "openid")
	if err != nil {
		t.Fatalf("requestDeviceCode: %v", err)
	}
	if resp.UserCode != "ABCD-1234" {
		t.Errorf("user_code = %q", resp.UserCode)
	}
	if resp.DeviceCode != "devcode123" {
		t.Errorf("device_code = %q", resp.DeviceCode)
	}
}

func TestPollDeviceToken_PendingThenSuccess(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "authorization_pending"}) //nolint:errcheck
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{ //nolint:errcheck
			"access_token": "newaccess",
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	defer server.Close()

	// First poll: pending
	tok, pending, err := pollDeviceToken(server.URL, "client1", "devcode")
	if err != nil {
		t.Fatalf("first poll error: %v", err)
	}
	if !pending {
		t.Error("expected pending=true on first poll")
	}
	if tok != nil {
		t.Error("expected nil token on pending")
	}

	// Second poll: success
	tok, pending, err = pollDeviceToken(server.URL, "client1", "devcode")
	if err != nil {
		t.Fatalf("second poll error: %v", err)
	}
	if pending {
		t.Error("expected pending=false on success")
	}
	if tok == nil || tok.AccessToken != "newaccess" {
		t.Errorf("unexpected token: %+v", tok)
	}
}

func TestRunDeviceFlow_PrintsURL(t *testing.T) {
	dr := deviceAuthResponse{
		DeviceCode:      "dc",
		UserCode:        "USER-CODE",
		VerificationURI: "https://auth.example.com/device",
		ExpiresIn:       5,
		Interval:        1,
	}
	pollCount := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/device_authorization", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(dr) //nolint:errcheck
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		pollCount++
		if pollCount < 2 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "authorization_pending"}) //nolint:errcheck
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{ //nolint:errcheck
			"access_token": "tok",
			"token_type":   "Bearer",
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	var buf bytes.Buffer
	tok, err := RunDeviceFlow(server.URL, "client1", "", &buf)
	if err != nil {
		t.Fatalf("RunDeviceFlow: %v", err)
	}
	if tok.AccessToken != "tok" {
		t.Errorf("access_token = %q", tok.AccessToken)
	}
	if !strings.Contains(buf.String(), "https://auth.example.com/device") {
		t.Errorf("stderr should contain verification URI, got: %q", buf.String())
	}
}
