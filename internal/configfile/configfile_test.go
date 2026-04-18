package configfile

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseFile_ValidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	content := `
# Trino connection settings
host=trino.example.com
port=443
ssl=true
insecure=false
catalog=hive
schema=default
user=admin
password=secret
format=json
`
	os.WriteFile(path, []byte(content), 0644)

	props, err := ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if props["host"] != "trino.example.com" {
		t.Errorf("host = %q, want %q", props["host"], "trino.example.com")
	}
	if props["port"] != "443" {
		t.Errorf("port = %q, want %q", props["port"], "443")
	}
	if props["ssl"] != "true" {
		t.Errorf("ssl = %q, want %q", props["ssl"], "true")
	}
	if props["user"] != "admin" {
		t.Errorf("user = %q, want %q", props["user"], "admin")
	}
	if props["password"] != "secret" {
		t.Errorf("password = %q, want %q", props["password"], "secret")
	}
}

func TestParseFile_CommentsAndBlankLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	content := `# This is a comment

host=localhost

# Another comment
user=admin
`
	os.WriteFile(path, []byte(content), 0644)

	props, err := ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if len(props) != 2 {
		t.Fatalf("expected 2 properties, got %d", len(props))
	}
	if props["host"] != "localhost" {
		t.Errorf("host = %q, want localhost", props["host"])
	}
	if props["user"] != "admin" {
		t.Errorf("user = %q, want admin", props["user"])
	}
}

func TestParseFile_EmptyValues(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	content := `host=localhost
password=
user=admin
`
	os.WriteFile(path, []byte(content), 0644)

	props, err := ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if _, exists := props["password"]; exists {
		t.Error("empty password value should not be in props")
	}
	if len(props) != 2 {
		t.Errorf("expected 2 properties, got %d", len(props))
	}
}

func TestParseFile_MalformedLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	content := `host=localhost
this line has no equals sign
user=admin
`
	os.WriteFile(path, []byte(content), 0644)

	_, err := ParseFile(path)
	if err == nil {
		t.Fatal("expected error for malformed line")
	}
	parseErr, ok := err.(*ParseError)
	if !ok {
		t.Fatalf("expected *ParseError, got %T", err)
	}
	if parseErr.Line != 2 {
		t.Errorf("error line = %d, want 2", parseErr.Line)
	}
	if parseErr.Path != path {
		t.Errorf("error path = %q, want %q", parseErr.Path, path)
	}
	if !strings.Contains(parseErr.Error(), "line has no equals sign") {
		t.Errorf("error message should contain the malformed content, got: %s", parseErr.Error())
	}
}

func TestParseFile_NonexistentFile(t *testing.T) {
	_, err := ParseFile("/nonexistent/config.properties")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestParseFile_ValueWithEquals(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	content := `host=localhost
password=secret=value
`
	os.WriteFile(path, []byte(content), 0644)

	props, err := ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if props["password"] != "secret=value" {
		t.Errorf("password = %q, want %q", props["password"], "secret=value")
	}
}

func TestParseFile_WhitespaceHandling(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.properties")
	content := `  host  =  localhost
user = admin
`
	os.WriteFile(path, []byte(content), 0644)

	props, err := ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if props["host"] != "localhost" {
		t.Errorf("host = %q, want %q", props["host"], "localhost")
	}
	if props["user"] != "admin" {
		t.Errorf("user = %q, want %q", props["user"], "admin")
	}
}

func TestValidateKeys_KnownKeys(t *testing.T) {
	props := map[string]string{
		"host":     "localhost",
		"port":     "8080",
		"ssl":      "true",
		"user":     "admin",
		"password": "secret",
	}
	result := ValidateKeys(props)
	if len(result) != len(props) {
		t.Errorf("all known keys should be preserved, got %d keys", len(result))
	}
}

func TestValidateKeys_UnknownKey(t *testing.T) {
	props := map[string]string{
		"host":       "localhost",
		"unknownkey": "value",
	}
	result := ValidateKeys(props)
	if _, ok := result["unknownkey"]; !ok {
		t.Error("unknown keys should still be present in result")
	}
	if len(result) != 2 {
		t.Errorf("expected 2 keys, got %d", len(result))
	}
}

func TestValidateKeys_QueryKey(t *testing.T) {
	props := map[string]string{
		"host":  "localhost",
		"query": "SELECT 1",
	}
	result := ValidateKeys(props)
	if _, ok := result["query"]; !ok {
		t.Error("query key should still be present in result")
	}
}

func TestParseError_ErrorMessageFormat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.properties")
	// Line 1 is valid, line 2 is malformed
	content := "host=localhost\nbad line here\n"
	os.WriteFile(path, []byte(content), 0644)

	_, err := ParseFile(path)
	if err == nil {
		t.Fatal("expected error for malformed line")
	}

	errMsg := err.Error()

	// Error message must contain file path
	if !strings.Contains(errMsg, path) {
		t.Errorf("error message should contain file path %q, got: %s", path, errMsg)
	}

	// Error message must contain line number (2)
	if !strings.Contains(errMsg, ":2:") {
		t.Errorf("error message should contain line number :2:, got: %s", errMsg)
	}

	// Error message must contain the malformed content
	if !strings.Contains(errMsg, "bad line here") {
		t.Errorf("error message should contain malformed content, got: %s", errMsg)
	}

	// Must follow "malformed config line in <path>:<line>: <content>" format
	parseErr, ok := err.(*ParseError)
	if !ok {
		t.Fatalf("expected *ParseError, got %T", err)
	}
	expected := fmt.Sprintf("malformed config line in %s:2: %q", path, "bad line here")
	if parseErr.Error() != expected {
		t.Errorf("error = %q, want %q", parseErr.Error(), expected)
	}
}

func TestValidateKeys_UnknownKeyWarning(t *testing.T) {
	props := map[string]string{
		"host":        "localhost",
		"unknown_key": "value",
	}

	// Capture stderr
	old := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	ValidateKeys(props)

	w.Close()
	os.Stderr = old

	var buf strings.Builder
	io.Copy(&buf, r)
	output := buf.String()

	if !strings.Contains(output, "Warning: unrecognized config key") {
		t.Errorf("stderr should contain unknown key warning, got: %s", output)
	}
	if !strings.Contains(output, "unknown_key") {
		t.Errorf("stderr should mention the unknown key name, got: %s", output)
	}
}

func TestParseFile_EnvVarExpansion(t *testing.T) {
	tests := []struct {
		name    string
		content string
		envVars map[string]string
		want    map[string]string
	}{
		{
			name:    "resolves ${VAR} to env value",
			content: "host=${TEST_TRINO_HOST}\nuser=${TEST_TRINO_USER}",
			envVars: map[string]string{"TEST_TRINO_HOST": "trino.example.com", "TEST_TRINO_USER": "admin"},
			want:    map[string]string{"host": "trino.example.com", "user": "admin"},
		},
		{
			name:    "unset ${VAR} resolves to empty (treated as unset)",
			content: "host=${TEST_TRINO_MISSING_VAR}\nuser=admin",
			envVars: map[string]string{},
			want:    map[string]string{"user": "admin"},
		},
		{
			name:    "literal values pass through unchanged",
			content: "host=trino.example.com\nuser=admin\npassword=secret",
			envVars: map[string]string{},
			want:    map[string]string{"host": "trino.example.com", "user": "admin", "password": "secret"},
		},
		{
			name:    "mixed literal and variable values",
			content: "host=${TEST_TRINO_HOST}\nport=8080\nuser=admin",
			envVars: map[string]string{"TEST_TRINO_HOST": "trino.prod.com"},
			want:    map[string]string{"host": "trino.prod.com", "port": "8080", "user": "admin"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}

			dir := t.TempDir()
			path := filepath.Join(dir, "config.properties")
			os.WriteFile(path, []byte(tt.content), 0644)

			props, err := ParseFile(path)
			if err != nil {
				t.Fatalf("ParseFile returned error: %v", err)
			}

			for k, v := range tt.want {
				if props[k] != v {
					t.Errorf("props[%q] = %q, want %q", k, props[k], v)
				}
			}
			if len(props) != len(tt.want) {
				t.Errorf("got %d props, want %d", len(props), len(tt.want))
			}
		})
	}
}

func TestValidateKeys_QueryKeyWarning(t *testing.T) {
	props := map[string]string{
		"host":  "localhost",
		"query": "SELECT 1",
	}

	// Capture stderr
	old := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	ValidateKeys(props)

	w.Close()
	os.Stderr = old

	var buf strings.Builder
	io.Copy(&buf, r)
	output := buf.String()

	if !strings.Contains(output, "Warning:") {
		t.Errorf("stderr should contain warning for query key, got: %s", output)
	}
	if !strings.Contains(output, "query") {
		t.Errorf("stderr should mention 'query' key, got: %s", output)
	}
	if !strings.Contains(output, "--query flag") {
		t.Errorf("stderr should mention --query flag, got: %s", output)
	}
}
