package oauth2

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveAndLoadToken(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	tok := &CachedToken{
		AccessToken:  "access123",
		RefreshToken: "refresh456",
		Expiry:       time.Now().Add(time.Hour).Truncate(time.Second),
		TokenType:    "Bearer",
	}

	if err := SaveToken("localhost", 8080, tok); err != nil {
		t.Fatalf("SaveToken: %v", err)
	}

	loaded := LoadToken("localhost", 8080)
	if loaded == nil {
		t.Fatal("LoadToken returned nil after save")
	}
	if loaded.AccessToken != tok.AccessToken {
		t.Errorf("access token: want %q got %q", tok.AccessToken, loaded.AccessToken)
	}
	if loaded.RefreshToken != tok.RefreshToken {
		t.Errorf("refresh token: want %q got %q", tok.RefreshToken, loaded.RefreshToken)
	}
}

func TestLoadToken_MissingFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	result := LoadToken("nowhere", 9999)
	if result != nil {
		t.Errorf("expected nil for missing file, got %+v", result)
	}
}

func TestLoadToken_CorruptedFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	cacheDir := filepath.Join(dir, ".config", "trino-super-cli", "tokens")
	os.MkdirAll(cacheDir, 0700)
	os.WriteFile(filepath.Join(cacheDir, "localhost-8080.json"), []byte("not json{{{"), 0600)

	result := LoadToken("localhost", 8080)
	if result != nil {
		t.Errorf("expected nil for corrupted file, got %+v", result)
	}
}

func TestDeleteToken(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	tok := &CachedToken{AccessToken: "x", TokenType: "Bearer"}
	SaveToken("localhost", 8080, tok)

	if err := DeleteToken("localhost", 8080); err != nil {
		t.Fatalf("DeleteToken: %v", err)
	}
	if LoadToken("localhost", 8080) != nil {
		t.Error("expected nil after delete")
	}
}

func TestDeleteToken_NotExist(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	if err := DeleteToken("ghost", 1); err != nil {
		t.Errorf("DeleteToken on missing file should return nil, got %v", err)
	}
}

func TestSaveToken_FilePermissions(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	tok := &CachedToken{AccessToken: "x", TokenType: "Bearer"}
	if err := SaveToken("localhost", 8080, tok); err != nil {
		t.Fatalf("SaveToken: %v", err)
	}

	cacheDir := filepath.Join(dir, ".config", "trino-super-cli", "tokens")
	info, err := os.Stat(filepath.Join(cacheDir, "localhost-8080.json"))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("expected file permissions 0600, got %o", perm)
	}
}

func TestCachedToken_IsExpired(t *testing.T) {
	cases := []struct {
		name    string
		expiry  time.Time
		buffer  time.Duration
		want    bool
	}{
		{"zero expiry = never expired", time.Time{}, 0, false},
		{"future = not expired", time.Now().Add(time.Hour), 0, false},
		{"past = expired", time.Now().Add(-time.Second), 0, true},
		{"within buffer = expired", time.Now().Add(20 * time.Second), 30 * time.Second, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tok := &CachedToken{Expiry: tc.expiry}
			if got := tok.IsExpired(tc.buffer); got != tc.want {
				t.Errorf("IsExpired = %v, want %v", got, tc.want)
			}
		})
	}
}
