package oauth2

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// deviceAuthResponse is the response from the device authorization endpoint (RFC 8628).
type deviceAuthResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete,omitempty"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

const defaultPollInterval = 5 * time.Second

// RunDeviceFlow executes the OAuth2 Device Authorization flow (RFC 8628).
// It requests a device code, prints the verification URL and user code to stderr,
// then polls the token endpoint until the user completes login or the code expires.
func RunDeviceFlow(authServerURL, clientID, scopes string, stderr io.Writer) (*TokenResponse, error) {
	deviceResp, err := requestDeviceCode(authServerURL+"/device_authorization", clientID, scopes)
	if err != nil {
		return nil, err
	}

	// Print instructions to stderr.
	fmt.Fprintln(stderr, "\nOpen the following URL in your browser to authenticate:")
	if deviceResp.VerificationURIComplete != "" {
		fmt.Fprintf(stderr, "  %s\n", deviceResp.VerificationURIComplete)
	} else {
		fmt.Fprintf(stderr, "  %s\n", deviceResp.VerificationURI)
		fmt.Fprintf(stderr, "  Code: %s\n", deviceResp.UserCode)
	}
	fmt.Fprintf(stderr, "Waiting for authentication (expires in %ds)...\n\n", deviceResp.ExpiresIn)

	interval := defaultPollInterval
	if deviceResp.Interval > 0 {
		interval = time.Duration(deviceResp.Interval) * time.Second
	}
	deadline := time.Now().Add(time.Duration(deviceResp.ExpiresIn) * time.Second)

	for time.Now().Before(deadline) {
		time.Sleep(interval)
		tok, pending, err := pollDeviceToken(authServerURL+"/token", clientID, deviceResp.DeviceCode)
		if err != nil {
			return nil, err
		}
		if pending {
			continue
		}
		return tok, nil
	}
	return nil, fmt.Errorf("OAuth2 device authentication timed out — code expired")
}

// requestDeviceCode POSTs to the device authorization endpoint and returns the device auth response.
func requestDeviceCode(deviceAuthURL, clientID, scopes string) (*deviceAuthResponse, error) {
	data := url.Values{}
	data.Set("client_id", clientID)
	if scopes != "" {
		data.Set("scope", scopes)
	}

	resp, err := http.PostForm(deviceAuthURL, data) //nolint:noctx
	if err != nil {
		return nil, fmt.Errorf("device authorization request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("device authorization endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var dr deviceAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&dr); err != nil {
		return nil, fmt.Errorf("failed to decode device authorization response: %w", err)
	}
	return &dr, nil
}

// pollDeviceToken polls the token endpoint for a device authorization grant.
// Returns (token, false, nil) on success, (nil, true, nil) when still pending,
// and (nil, false, err) on a terminal error.
func pollDeviceToken(tokenURL, clientID, deviceCode string) (*TokenResponse, bool, error) {
	data := url.Values{}
	data.Set("grant_type", "urn:ietf:params:oauth2:grant-type:device_code")
	data.Set("device_code", deviceCode)
	data.Set("client_id", clientID)

	resp, err := http.PostForm(tokenURL, data) //nolint:noctx
	if err != nil {
		return nil, false, fmt.Errorf("token poll request failed: %w", err)
	}
	defer resp.Body.Close()

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, false, fmt.Errorf("failed to decode poll response: %w", err)
	}

	if resp.StatusCode == http.StatusOK {
		accessToken, _ := body["access_token"].(string)
		if accessToken == "" {
			return nil, false, fmt.Errorf("token endpoint returned empty access token")
		}
		tok := &TokenResponse{
			AccessToken:  accessToken,
			TokenType:    "Bearer",
			RefreshToken: stringVal(body, "refresh_token"),
			Scope:        stringVal(body, "scope"),
		}
		if exp, ok := body["expires_in"].(float64); ok {
			tok.ExpiresIn = int(exp)
		}
		return tok, false, nil
	}

	errCode := stringVal(body, "error")
	switch errCode {
	case "authorization_pending", "slow_down":
		return nil, true, nil
	case "access_denied":
		return nil, false, fmt.Errorf("OAuth2 device authentication was denied by the user")
	case "expired_token":
		return nil, false, fmt.Errorf("OAuth2 device code expired — please re-run the command")
	default:
		desc := stringVal(body, "error_description")
		return nil, false, fmt.Errorf("device token error %q: %s", errCode, desc)
	}
}

func stringVal(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return v
}
