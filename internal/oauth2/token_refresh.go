package oauth2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// RefreshError is returned when a token refresh fails.
type RefreshError struct {
	Cause error
}

func (e *RefreshError) Error() string {
	return fmt.Sprintf("token refresh failed: %v", e.Cause)
}

func (e *RefreshError) Unwrap() error { return e.Cause }

// RefreshToken exchanges a refresh token for a new access token at the token endpoint.
func RefreshToken(tokenURL, clientID, refreshToken string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", refreshToken)
	data.Set("client_id", clientID)

	resp, err := http.PostForm(tokenURL, data) //nolint:noctx
	if err != nil {
		return nil, &RefreshError{Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errBody) //nolint:errcheck
		desc, _ := errBody["error_description"].(string)
		errCode, _ := errBody["error"].(string)
		return nil, &RefreshError{Cause: fmt.Errorf("token endpoint returned %d: %s — %s", resp.StatusCode, errCode, desc)}
	}

	var tok TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return nil, &RefreshError{Cause: fmt.Errorf("failed to decode refresh response: %w", err)}
	}
	if tok.AccessToken == "" {
		return nil, &RefreshError{Cause: fmt.Errorf("token endpoint returned empty access token")}
	}
	if tok.TokenType == "" {
		tok.TokenType = "Bearer"
	}
	return &tok, nil
}
