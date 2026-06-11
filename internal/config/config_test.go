package config

import (
	"strings"
	"testing"
)

func TestParseFlags_AllFlags(t *testing.T) {
	args := []string{
		"--host", "trino.example.com",
		"--port", "443",
		"--ssl",
		"--insecure",
		"--catalog", "hive",
		"--schema", "default",
		"--user", "admin",
		"--password", "secret",
		"--query", "SELECT 1",
		"--format", "json",
	}
	cfg, _, err := ParseFlags(args, nil, nil)
	if err != nil {
		t.Fatalf("ParseFlags returned error: %v", err)
	}
	if cfg.Host != "trino.example.com" {
		t.Errorf("Host = %q, want %q", cfg.Host, "trino.example.com")
	}
	if cfg.Port != 443 {
		t.Errorf("Port = %d, want %d", cfg.Port, 443)
	}
	if cfg.SSL != true {
		t.Errorf("SSL = %v, want true", cfg.SSL)
	}
	if cfg.Insecure != true {
		t.Errorf("Insecure = %v, want true", cfg.Insecure)
	}
	if cfg.Catalog != "hive" {
		t.Errorf("Catalog = %q, want %q", cfg.Catalog, "hive")
	}
	if cfg.Schema != "default" {
		t.Errorf("Schema = %q, want %q", cfg.Schema, "default")
	}
	if cfg.User != "admin" {
		t.Errorf("User = %q, want %q", cfg.User, "admin")
	}
	if cfg.Password != "secret" {
		t.Errorf("Password = %q, want %q", cfg.Password, "secret")
	}
	if cfg.Query != "SELECT 1" {
		t.Errorf("Query = %q, want %q", cfg.Query, "SELECT 1")
	}
	if cfg.Format != "json" {
		t.Errorf("Format = %q, want %q", cfg.Format, "json")
	}
}

func TestParseFlags_Defaults(t *testing.T) {
	args := []string{
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
		"--query", "SELECT 1",
	}
	cfg, _, err := ParseFlags(args, nil, nil)
	if err != nil {
		t.Fatalf("ParseFlags returned error: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("default Port = %d, want 8080", cfg.Port)
	}
	if cfg.SSL != false {
		t.Errorf("default SSL = %v, want false", cfg.SSL)
	}
	if cfg.Insecure != false {
		t.Errorf("default Insecure = %v, want false", cfg.Insecure)
	}
	if cfg.Format != "json" {
		t.Errorf("default Format = %q, want %q", cfg.Format, "json")
	}
}

func TestParseFlags_QueryFromStdin(t *testing.T) {
	args := []string{
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
	}
	stdin := strings.NewReader("SELECT * FROM sys.node")
	cfg, _, err := ParseFlags(args, stdin, nil)
	if err != nil {
		t.Fatalf("ParseFlags returned error: %v", err)
	}
	if cfg.Query != "SELECT * FROM sys.node" {
		t.Errorf("Query from stdin = %q, want %q", cfg.Query, "SELECT * FROM sys.node")
	}
}

func TestValidate_MissingRequiredFlags(t *testing.T) {
	cfg := &Config{
		Query:  "SELECT 1",
		Format: "json",
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate should return error for missing flags")
	}
	usageErr, ok := err.(*UsageError)
	if !ok {
		t.Fatalf("expected *UsageError, got %T", err)
	}
	if !strings.Contains(usageErr.Message, "--host") {
		t.Errorf("error should mention --host, got %q", usageErr.Message)
	}
	if !strings.Contains(usageErr.Message, "TRINO_HOST") {
		t.Errorf("error should mention TRINO_HOST, got %q", usageErr.Message)
	}
	if !strings.Contains(usageErr.Message, "--user") {
		t.Errorf("error should mention --user, got %q", usageErr.Message)
	}
	if !strings.Contains(usageErr.Message, "TRINO_USER") {
		t.Errorf("error should mention TRINO_USER, got %q", usageErr.Message)
	}
	if !strings.Contains(usageErr.Message, "--password") {
		t.Errorf("error should mention --password, got %q", usageErr.Message)
	}
	if !strings.Contains(usageErr.Message, "TRINO_PASSWORD") {
		t.Errorf("error should mention TRINO_PASSWORD, got %q", usageErr.Message)
	}
}

func TestValidate_NoQuery(t *testing.T) {
	cfg := &Config{
		Host:     "localhost",
		User:     "admin",
		Password: "secret",
		Format:   "json",
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate should return error when no query provided")
	}
	if _, ok := err.(*UsageError); !ok {
		t.Fatalf("expected *UsageError, got %T", err)
	}
}

func TestValidate_UnsupportedFormat(t *testing.T) {
	cfg := &Config{
		Host:     "localhost",
		User:     "admin",
		Password: "secret",
		Query:    "SELECT 1",
		Format:   "csv",
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate should return error for unsupported format")
	}
	usageErr, ok := err.(*UsageError)
	if !ok {
		t.Fatalf("expected *UsageError, got %T", err)
	}
	if !strings.Contains(usageErr.Message, "csv") {
		t.Errorf("error should mention format 'csv', got %q", usageErr.Message)
	}
}

func TestValidate_Valid(t *testing.T) {
	cfg := &Config{
		Host:     "localhost",
		User:     "admin",
		Password: "secret",
		Query:    "SELECT 1",
		Format:   "json",
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate should pass for valid config, got: %v", err)
	}
}

func TestValidate_ActionAndQueryBothSet(t *testing.T) {
	cfg := &Config{
		Host:     "localhost",
		User:     "admin",
		Password: "secret",
		Query:    "SELECT 1",
		Action:   "list-catalogs",
		Format:   "json",
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error when both --action and --query are set")
	}
	if _, ok := err.(*UsageError); !ok {
		t.Fatalf("expected *UsageError, got %T", err)
	}
	if !strings.Contains(err.Error(), "mutually exclusive") {
		t.Errorf("error should mention mutually exclusive, got: %s", err.Error())
	}
}

func TestValidate_ActionWithoutQueryValid(t *testing.T) {
	cfg := &Config{
		Host:     "localhost",
		User:     "admin",
		Password: "secret",
		Action:   "list-catalogs",
		Format:   "table",
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate should pass with --action and no --query, got: %v", err)
	}
}

func TestValidate_NeitherActionNorQuery(t *testing.T) {
	cfg := &Config{
		Host:     "localhost",
		User:     "admin",
		Password: "secret",
		Format:   "json",
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error when neither --action nor --query is set")
	}
	if !strings.Contains(err.Error(), "provide either") {
		t.Errorf("error should mention 'provide either', got: %s", err.Error())
	}
}

func TestValidate_TableFormatAccepted(t *testing.T) {
	cfg := &Config{
		Host:     "localhost",
		User:     "admin",
		Password: "secret",
		Query:    "SELECT 1",
		Format:   "table",
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate should accept 'table' format, got: %v", err)
	}
}

func TestParseFlags_ActionFlag(t *testing.T) {
	args := []string{"--action", "list-catalogs", "--host", "localhost", "--user", "admin", "--password", "secret"}
	cfg, fset, err := ParseFlags(args, nil, nil)
	if err != nil {
		t.Fatalf("ParseFlags returned error: %v", err)
	}
	if cfg.Action != "list-catalogs" {
		t.Errorf("Action = %q, want %q", cfg.Action, "list-catalogs")
	}
	if !fset.IsSet("action") {
		t.Error("action should be tracked as set")
	}
}

func TestBaseURL_HTTP(t *testing.T) {
	cfg := &Config{Host: "localhost", Port: 8080, SSL: false}
	want := "http://localhost:8080"
	if got := cfg.BaseURL(); got != want {
		t.Errorf("BaseURL() = %q, want %q", got, want)
	}
}

func TestBaseURL_HTTPS(t *testing.T) {
	cfg := &Config{Host: "trino.example.com", Port: 443, SSL: true}
	want := "https://trino.example.com:443"
	if got := cfg.BaseURL(); got != want {
		t.Errorf("BaseURL() = %q, want %q", got, want)
	}
}

func TestParseFlags_LimitDefault(t *testing.T) {
	args := []string{
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
		"--query", "SELECT 1",
	}
	cfg, _, err := ParseFlags(args, nil, nil)
	if err != nil {
		t.Fatalf("ParseFlags returned error: %v", err)
	}
	if cfg.Limit != 200 {
		t.Errorf("default Limit = %d, want 200", cfg.Limit)
	}
}

func TestParseFlags_LimitCustom(t *testing.T) {
	args := []string{
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
		"--query", "SELECT 1",
		"--limit", "50",
	}
	cfg, _, err := ParseFlags(args, nil, nil)
	if err != nil {
		t.Fatalf("ParseFlags returned error: %v", err)
	}
	if cfg.Limit != 50 {
		t.Errorf("Limit = %d, want 50", cfg.Limit)
	}
}

func TestMergeFromEnv_InvalidPort(t *testing.T) {
	t.Setenv("TRINO_PORT", "notanumber")
	cfg := &Config{Port: 8080}
	fset := newFlagsSet()

	err := cfg.MergeFromEnv(fset)
	if err == nil {
		t.Fatal("expected error for invalid TRINO_PORT")
	}
	if !strings.Contains(err.Error(), "TRINO_PORT") {
		t.Errorf("error should mention TRINO_PORT, got: %s", err.Error())
	}
}

func TestMergeFromEnv_InvalidSSL(t *testing.T) {
	t.Setenv("TRINO_SSL", "yes")
	cfg := &Config{}
	fset := newFlagsSet()

	err := cfg.MergeFromEnv(fset)
	if err == nil {
		t.Fatal("expected error for invalid TRINO_SSL")
	}
	if !strings.Contains(err.Error(), "TRINO_SSL") {
		t.Errorf("error should mention TRINO_SSL, got: %s", err.Error())
	}
}

func TestMergeFromEnv_InvalidInsecure(t *testing.T) {
	t.Setenv("TRINO_INSECURE", "maybe")
	cfg := &Config{}
	fset := newFlagsSet()

	err := cfg.MergeFromEnv(fset)
	if err == nil {
		t.Fatal("expected error for invalid TRINO_INSECURE")
	}
	if !strings.Contains(err.Error(), "TRINO_INSECURE") {
		t.Errorf("error should mention TRINO_INSECURE, got: %s", err.Error())
	}
}

func TestValidate_NegativeLimit(t *testing.T) {
	cfg := &Config{
		Host:     "localhost",
		User:     "admin",
		Password: "secret",
		Query:    "SELECT 1",
		Format:   "json",
		Limit:    -1,
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for negative limit")
	}
	if !strings.Contains(err.Error(), "--limit") {
		t.Errorf("error should mention --limit, got: %s", err.Error())
	}
}

func TestParseFlags_TimeoutDefault(t *testing.T) {
	args := []string{
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
		"--query", "SELECT 1",
	}
	cfg, _, err := ParseFlags(args, nil, nil)
	if err != nil {
		t.Fatalf("ParseFlags returned error: %v", err)
	}
	if cfg.Timeout != 60 {
		t.Errorf("default Timeout = %d, want 60", cfg.Timeout)
	}
}

func TestParseFlags_TimeoutCustom(t *testing.T) {
	args := []string{
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
		"--query", "SELECT 1",
		"--timeout", "120",
	}
	cfg, _, err := ParseFlags(args, nil, nil)
	if err != nil {
		t.Fatalf("ParseFlags returned error: %v", err)
	}
	if cfg.Timeout != 120 {
		t.Errorf("Timeout = %d, want 120", cfg.Timeout)
	}
}

func TestMergeFromEnv_Timeout(t *testing.T) {
	t.Setenv("TRINO_TIMEOUT", "90")
	cfg := &Config{}
	fset := newFlagsSet()

	err := cfg.MergeFromEnv(fset)
	if err != nil {
		t.Fatalf("MergeFromEnv returned error: %v", err)
	}
	if cfg.Timeout != 90 {
		t.Errorf("Timeout = %d, want 90", cfg.Timeout)
	}
}

func TestMergeFromEnv_TimeoutInvalid(t *testing.T) {
	t.Setenv("TRINO_TIMEOUT", "notanumber")
	cfg := &Config{}
	fset := newFlagsSet()

	err := cfg.MergeFromEnv(fset)
	if err == nil {
		t.Fatal("expected error for invalid TRINO_TIMEOUT")
	}
	if !strings.Contains(err.Error(), "TRINO_TIMEOUT") {
		t.Errorf("error should mention TRINO_TIMEOUT, got: %s", err.Error())
	}
}

func TestMergeFromEnv_OAuth2Keys(t *testing.T) {
	cfg := &Config{}
	fset := newFlagsSet()

	t.Setenv("TRINO_AUTH_TYPE", "oauth2")
	t.Setenv("TRINO_OAUTH2_CLIENT_ID", "envclient")
	t.Setenv("TRINO_OAUTH2_SCOPES", "openid")
	t.Setenv("TRINO_OAUTH2_SERVER_URL", "https://auth.env.example.com")

	if err := cfg.MergeFromEnv(fset); err != nil {
		t.Fatalf("MergeFromEnv: %v", err)
	}
	if cfg.OAuth2.AuthType != "oauth2" {
		t.Errorf("TRINO_AUTH_TYPE = %q, want oauth2", cfg.OAuth2.AuthType)
	}
	if cfg.OAuth2.ClientID != "envclient" {
		t.Errorf("TRINO_OAUTH2_CLIENT_ID = %q", cfg.OAuth2.ClientID)
	}
	if cfg.OAuth2.Scopes != "openid" {
		t.Errorf("TRINO_OAUTH2_SCOPES = %q", cfg.OAuth2.Scopes)
	}
	if cfg.OAuth2.AuthorizationServerURL != "https://auth.env.example.com" {
		t.Errorf("TRINO_OAUTH2_SERVER_URL = %q", cfg.OAuth2.AuthorizationServerURL)
	}
}

func TestValidate_OAuth2SkipsUserPassword(t *testing.T) {
	cfg := &Config{
		Host:   "trino.example.com",
		Query:  "SELECT 1",
		Format: "json",
		OAuth2: OAuth2Config{AuthType: "oauth2"},
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate with oauth2 should not require user/password: %v", err)
	}
}

func TestValidate_InvalidAuthType(t *testing.T) {
	cfg := &Config{
		Host:  "trino.example.com",
		User:  "admin",
		Query: "SELECT 1",
		OAuth2: OAuth2Config{AuthType: "saml"},
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for invalid auth type")
	}
	if !strings.Contains(err.Error(), "unsupported auth type") {
		t.Errorf("error should mention unsupported auth type, got: %v", err)
	}
}
