package oauth2

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// CachedToken is the on-disk representation of an OAuth2 token for a cluster.
type CachedToken struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Expiry       time.Time `json:"expiry,omitempty"`
	TokenType    string    `json:"token_type"`
}

// IsExpired reports whether the access token is expired or will expire within the given buffer.
func (t *CachedToken) IsExpired(buffer time.Duration) bool {
	if t.Expiry.IsZero() {
		return false
	}
	return time.Now().Add(buffer).After(t.Expiry)
}

// tokenCacheDir returns the directory where token cache files are stored.
func tokenCacheDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".config", "trino-super-cli", "tokens"), nil
}

// tokenCachePath returns the file path for the token cache of the given host and port.
func tokenCachePath(host string, port int) (string, error) {
	dir, err := tokenCacheDir()
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("%s-%d.json", host, port)
	return filepath.Join(dir, name), nil
}

// LoadToken reads a cached token for the given host and port.
// Returns nil (no error) if the file does not exist or is unreadable.
func LoadToken(host string, port int) *CachedToken {
	path, err := tokenCachePath(host, port)
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var t CachedToken
	if err := json.Unmarshal(data, &t); err != nil {
		return nil
	}
	return &t
}

// SaveToken writes a token to the cache for the given host and port.
// The file is created with 0600 permissions.
func SaveToken(host string, port int, t *CachedToken) error {
	dir, err := tokenCacheDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("cannot create token cache directory: %w", err)
	}
	data, err := json.Marshal(t)
	if err != nil {
		return fmt.Errorf("cannot marshal token: %w", err)
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-%d.json", host, port))
	return os.WriteFile(path, data, 0600)
}

// DeleteToken removes the cached token for the given host and port.
// Returns nil if the file does not exist.
func DeleteToken(host string, port int) error {
	path, err := tokenCachePath(host, port)
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
