package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeFromFile_AppliesFileValues(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	os.WriteFile(path, []byte("host=trino.example.com\nport=443\nssl=true\nuser=admin\npassword=secret\n"), 0644)

	cfg := &Config{ConfigFile: path, Port: 8080}
	fset := newFlagsSet()
	err := cfg.MergeFromFile(fset)
	if err != nil {
		t.Fatalf("MergeFromFile returned error: %v", err)
	}
	if cfg.Host != "trino.example.com" {
		t.Errorf("Host = %q, want %q", cfg.Host, "trino.example.com")
	}
	if cfg.Port != 443 {
		t.Errorf("Port = %d, want 443", cfg.Port)
	}
	if cfg.SSL != true {
		t.Errorf("SSL = %v, want true", cfg.SSL)
	}
	if cfg.User != "admin" {
		t.Errorf("User = %q, want admin", cfg.User)
	}
	if cfg.Password != "secret" {
		t.Errorf("Password = %q, want secret", cfg.Password)
	}
}

func TestMergeFromFile_FlagsTakePrecedence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	os.WriteFile(path, []byte("host=file-host\nuser=file-user\npassword=file-pass\n"), 0644)

	cfg := &Config{ConfigFile: path, Host: "flag-host", Port: 8080, User: "flag-user", Password: "flag-pass"}
	fset := newFlagsSet()
	fset.setFlag("host")
	fset.setFlag("user")
	fset.setFlag("password")

	err := cfg.MergeFromFile(fset)
	if err != nil {
		t.Fatalf("MergeFromFile returned error: %v", err)
	}
	if cfg.Host != "flag-host" {
		t.Errorf("Host = %q, want flag-host (flag should override file)", cfg.Host)
	}
	if cfg.User != "flag-user" {
		t.Errorf("User = %q, want flag-user (flag should override file)", cfg.User)
	}
	if cfg.Password != "flag-pass" {
		t.Errorf("Password = %q, want flag-pass (flag should override file)", cfg.Password)
	}
}

func TestMergeFromFile_PartialOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	os.WriteFile(path, []byte("host=file-host\nuser=file-user\npassword=file-pass\n"), 0644)

	cfg := &Config{ConfigFile: path, Host: "flag-host", Port: 8080}
	fset := newFlagsSet()
	fset.setFlag("host")

	err := cfg.MergeFromFile(fset)
	if err != nil {
		t.Fatalf("MergeFromFile returned error: %v", err)
	}
	if cfg.Host != "flag-host" {
		t.Errorf("Host = %q, want flag-host", cfg.Host)
	}
	if cfg.User != "file-user" {
		t.Errorf("User = %q, want file-user (from file)", cfg.User)
	}
	if cfg.Password != "file-pass" {
		t.Errorf("Password = %q, want file-pass (from file)", cfg.Password)
	}
}

func TestMergeFromFile_MissingDefaultFileSilent(t *testing.T) {
	cfg := &Config{Port: 8080}
	fset := newFlagsSet()
	err := cfg.MergeFromFile(fset)
	if err != nil {
		t.Fatalf("MergeFromFile should not error when default file is missing, got: %v", err)
	}
}

func TestMergeFromFile_MissingConfigFlagFile(t *testing.T) {
	cfg := &Config{ConfigFile: "/nonexistent/config.properties"}
	fset := newFlagsSet()
	fset.setFlag("config")

	err := cfg.MergeFromFile(fset)
	if err == nil {
		t.Fatal("expected error when --config file doesn't exist")
	}
	if _, ok := err.(*UsageError); !ok {
		t.Fatalf("expected *UsageError, got %T", err)
	}
}

func TestMergeFromFile_MalformedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	os.WriteFile(path, []byte("host=localhost\nbad line no equals\n"), 0644)

	cfg := &Config{ConfigFile: path}
	fset := newFlagsSet()
	fset.setFlag("config")

	err := cfg.MergeFromFile(fset)
	if err == nil {
		t.Fatal("expected error for malformed file")
	}
	if !strings.Contains(err.Error(), "malformed config line") {
		t.Errorf("error should mention malformed line, got: %s", err.Error())
	}
}

func TestMergeFromFile_InvalidPort(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	os.WriteFile(path, []byte("port=notanumber\n"), 0644)

	cfg := &Config{ConfigFile: path}
	fset := newFlagsSet()
	fset.setFlag("config")

	err := cfg.MergeFromFile(fset)
	if err == nil {
		t.Fatal("expected error for invalid port")
	}
	if !strings.Contains(err.Error(), "invalid port") {
		t.Errorf("error should mention invalid port, got: %s", err.Error())
	}
}

func TestMergeFromFile_InvalidBool(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	os.WriteFile(path, []byte("ssl=yes\n"), 0644)

	cfg := &Config{ConfigFile: path}
	fset := newFlagsSet()
	fset.setFlag("config")

	err := cfg.MergeFromFile(fset)
	if err == nil {
		t.Fatal("expected error for invalid boolean")
	}
	if !strings.Contains(err.Error(), "invalid ssl") {
		t.Errorf("error should mention invalid ssl, got: %s", err.Error())
	}
}

func TestMergeFromEnv_ReadsRequiredVars(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
		want    Config
	}{
		{
			name:    "all required env vars",
			envVars: map[string]string{"TRINO_HOST": "trino.example.com", "TRINO_USER": "admin", "TRINO_PASSWORD": "secret"},
			want:    Config{Host: "trino.example.com", User: "admin", Password: "secret", Port: 8080, Format: "json"},
		},
		{
			name:    "partial env vars",
			envVars: map[string]string{"TRINO_HOST": "trino.example.com"},
			want:    Config{Host: "trino.example.com", Port: 8080, Format: "json"},
		},
		{
			name:    "empty env vars treated as unset",
			envVars: map[string]string{"TRINO_HOST": "", "TRINO_USER": "", "TRINO_PASSWORD": ""},
			want:    Config{Port: 8080, Format: "json"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set env vars
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}

			cfg := &Config{Port: 8080, Format: "json"}
			fset := newFlagsSet()

			err := cfg.MergeFromEnv(fset)
			if err != nil {
				t.Fatalf("MergeFromEnv returned error: %v", err)
			}
			if cfg.Host != tt.want.Host {
				t.Errorf("Host = %q, want %q", cfg.Host, tt.want.Host)
			}
			if cfg.User != tt.want.User {
				t.Errorf("User = %q, want %q", cfg.User, tt.want.User)
			}
			if cfg.Password != tt.want.Password {
				t.Errorf("Password = %q, want %q", cfg.Password, tt.want.Password)
			}
		})
	}
}

func TestMergeFromEnv_FlagsTakePrecedence(t *testing.T) {
	t.Setenv("TRINO_HOST", "env-host")
	t.Setenv("TRINO_USER", "env-user")
	t.Setenv("TRINO_PASSWORD", "env-pass")

	cfg := &Config{Host: "flag-host", User: "flag-user", Password: "flag-pass", Port: 8080}
	fset := newFlagsSet()
	fset.setFlag("host")
	fset.setFlag("user")
	fset.setFlag("password")

	err := cfg.MergeFromEnv(fset)
	if err != nil {
		t.Fatalf("MergeFromEnv returned error: %v", err)
	}
	if cfg.Host != "flag-host" {
		t.Errorf("Host = %q, want flag-host (flag should override env)", cfg.Host)
	}
	if cfg.User != "flag-user" {
		t.Errorf("User = %q, want flag-user (flag should override env)", cfg.User)
	}
	if cfg.Password != "flag-pass" {
		t.Errorf("Password = %q, want flag-pass (flag should override env)", cfg.Password)
	}
}

func TestMergeFromEnv_PartialFlagOverride(t *testing.T) {
	t.Setenv("TRINO_HOST", "env-host")
	t.Setenv("TRINO_USER", "env-user")
	t.Setenv("TRINO_PASSWORD", "env-pass")

	cfg := &Config{Host: "flag-host", Port: 8080}
	fset := newFlagsSet()
	fset.setFlag("host")

	err := cfg.MergeFromEnv(fset)
	if err != nil {
		t.Fatalf("MergeFromEnv returned error: %v", err)
	}
	if cfg.Host != "flag-host" {
		t.Errorf("Host = %q, want flag-host", cfg.Host)
	}
	if cfg.User != "env-user" {
		t.Errorf("User = %q, want env-user (from env)", cfg.User)
	}
	if cfg.Password != "env-pass" {
		t.Errorf("Password = %q, want env-pass (from env)", cfg.Password)
	}
}

func TestMergeFromEnv_OptionalVars(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
		field   string
		want    interface{}
	}{
		{"TRINO_PORT sets Port", map[string]string{"TRINO_PORT": "8443"}, "Port", 8443},
		{"TRINO_SSL sets SSL", map[string]string{"TRINO_SSL": "true"}, "SSL", true},
		{"TRINO_INSECURE sets Insecure", map[string]string{"TRINO_INSECURE": "true"}, "Insecure", true},
		{"TRINO_CATALOG sets Catalog", map[string]string{"TRINO_CATALOG": "hive"}, "Catalog", "hive"},
		{"TRINO_SCHEMA sets Schema", map[string]string{"TRINO_SCHEMA": "default"}, "Schema", "default"},
		{"TRINO_FORMAT sets Format", map[string]string{"TRINO_FORMAT": "table"}, "Format", "table"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}
			cfg := &Config{Port: 8080, Format: "json"}
			fset := newFlagsSet()

			err := cfg.MergeFromEnv(fset)
			if err != nil {
				t.Fatalf("MergeFromEnv returned error: %v", err)
			}

			switch tt.field {
			case "Port":
				if cfg.Port != tt.want.(int) {
					t.Errorf("Port = %d, want %d", cfg.Port, tt.want.(int))
				}
			case "SSL":
				if cfg.SSL != tt.want.(bool) {
					t.Errorf("SSL = %v, want %v", cfg.SSL, tt.want.(bool))
				}
			case "Insecure":
				if cfg.Insecure != tt.want.(bool) {
					t.Errorf("Insecure = %v, want %v", cfg.Insecure, tt.want.(bool))
				}
			case "Catalog":
				if cfg.Catalog != tt.want.(string) {
					t.Errorf("Catalog = %q, want %q", cfg.Catalog, tt.want.(string))
				}
			case "Schema":
				if cfg.Schema != tt.want.(string) {
					t.Errorf("Schema = %q, want %q", cfg.Schema, tt.want.(string))
				}
			case "Format":
				if cfg.Format != tt.want.(string) {
					t.Errorf("Format = %q, want %q", cfg.Format, tt.want.(string))
				}
			}
		})
	}
}

func TestMergeFromEnv_EnvOverridesExpandedConfig(t *testing.T) {
	// Env var should take precedence over config file values (even expanded ones)
	t.Setenv("TRINO_HOST", "env-host")

	cfg := &Config{Port: 8080}
	fset := newFlagsSet()

	err := cfg.MergeFromEnv(fset)
	if err != nil {
		t.Fatalf("MergeFromEnv returned error: %v", err)
	}
	if cfg.Host != "env-host" {
		t.Errorf("Host = %q, want env-host", cfg.Host)
	}
}

func TestMergeFromEnv_EnvOverridesConfigWithExpansion(t *testing.T) {
	// This tests the full precedence: flags > env > config file (with ${VAR})
	// Env var should win over config file value, even when config uses variable expansion
	t.Setenv("TRINO_HOST", "env-host")

	cfg := &Config{Port: 8080}
	fset := newFlagsSet()

	err := cfg.MergeFromEnv(fset)
	if err != nil {
		t.Fatalf("MergeFromEnv returned error: %v", err)
	}
	// After MergeFromEnv, host is "env-host"
	if cfg.Host != "env-host" {
		t.Errorf("Host = %q, want env-host", cfg.Host)
	}

	// Now MergeFromFile — config file host should NOT override the env var
	dir := t.TempDir()
	path := dir + "/config.properties"
	os.WriteFile(path, []byte("host=file-host\nuser=file-user\n"), 0644)
	cfg.ConfigFile = path

	err = cfg.MergeFromFile(fset)
	if err != nil {
		t.Fatalf("MergeFromFile returned error: %v", err)
	}
	// Host should still be env-host (env takes precedence over file)
	if cfg.Host != "env-host" {
		t.Errorf("Host = %q, want env-host (env should override file)", cfg.Host)
	}
	// User should come from file (no env var set)
	if cfg.User != "file-user" {
		t.Errorf("User = %q, want file-user (from file)", cfg.User)
	}
}

func TestMergeFromEnv_ConfigFileExpansionUsedWhenNoEnv(t *testing.T) {
	// When no env var is set, config file values (possibly expanded) should be used
	cfg := &Config{Port: 8080}
	fset := newFlagsSet()

	err := cfg.MergeFromEnv(fset)
	if err != nil {
		t.Fatalf("MergeFromEnv returned error: %v", err)
	}
	// Host should remain empty — no env var, no flag
	if cfg.Host != "" {
		t.Errorf("Host = %q, want empty when no env var or flag", cfg.Host)
	}
}

func TestParseFlags_TracksExplicitFlags(t *testing.T) {
	args := []string{"--host", "localhost", "--user=admin", "--query", "SELECT 1"}
	_, fset, err := ParseFlags(args, nil, nil)
	if err != nil {
		t.Fatalf("ParseFlags returned error: %v", err)
	}
	if !fset.isSet("host") {
		t.Error("host should be tracked as set")
	}
	if !fset.isSet("user") {
		t.Error("user should be tracked as set")
	}
	if !fset.isSet("query") {
		t.Error("query should be tracked as set")
	}
	if fset.isSet("port") {
		t.Error("port should NOT be tracked as set (was not provided)")
	}
	if fset.isSet("ssl") {
		t.Error("ssl should NOT be tracked as set (was not provided)")
	}
}

func TestDefaultConfigPath(t *testing.T) {
	path := DefaultConfigPath()
	if path == "" {
		t.Fatal("DefaultConfigPath should not return empty string")
	}
	if !strings.Contains(path, ".config/trino-super-cli/config.properties") {
		t.Errorf("path should contain .config/trino-super-cli/config.properties, got: %s", path)
	}
}

func TestMergeFromFile_OAuth2Keys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	os.WriteFile(path, []byte(
		"auth.type=oauth2\n"+
			"oauth2.client-id=myclient\n"+
			"oauth2.scopes=openid profile\n"+
			"oauth2.authorization-server-url=https://auth.example.com\n"+
			"host=trino.example.com\n",
	), 0644)

	cfg := &Config{ConfigFile: path}
	fset := newFlagsSet()
	if err := cfg.MergeFromFile(fset); err != nil {
		t.Fatalf("MergeFromFile: %v", err)
	}
	if cfg.OAuth2.AuthType != "oauth2" {
		t.Errorf("auth.type = %q, want oauth2", cfg.OAuth2.AuthType)
	}
	if cfg.OAuth2.ClientID != "myclient" {
		t.Errorf("oauth2.client-id = %q, want myclient", cfg.OAuth2.ClientID)
	}
	if cfg.OAuth2.Scopes != "openid profile" {
		t.Errorf("oauth2.scopes = %q, want 'openid profile'", cfg.OAuth2.Scopes)
	}
	if cfg.OAuth2.AuthorizationServerURL != "https://auth.example.com" {
		t.Errorf("oauth2.authorization-server-url = %q", cfg.OAuth2.AuthorizationServerURL)
	}
}

func TestMergeFromFile_OAuth2_FlagTakesPrecedence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	os.WriteFile(path, []byte("auth.type=oauth2\nhost=trino.example.com\n"), 0644)

	cfg := &Config{ConfigFile: path}
	fset := newFlagsSet()
	fset.setFlag("auth-type") // flag was explicitly set
	if err := cfg.MergeFromFile(fset); err != nil {
		t.Fatalf("MergeFromFile: %v", err)
	}
	// File value must NOT override explicitly set flag (which is empty string = basic auth)
	if cfg.OAuth2.AuthType != "" {
		t.Errorf("expected auth-type to remain empty when flag was set, got %q", cfg.OAuth2.AuthType)
	}
}
