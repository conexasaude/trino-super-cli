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
