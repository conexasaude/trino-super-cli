package integration

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var binaryPath string

func TestMain(m *testing.M) {
	// Build the test binary
	binDir, err := os.MkdirTemp("", "trino-super-cli-integration-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create temp dir: %v\n", err)
		os.Exit(1)
	}
	defer os.RemoveAll(binDir)

	binaryPath = filepath.Join(binDir, "trino-super-cli")
	cmd := exec.Command("go", "build", "-o", binaryPath, ".")
	cmd.Dir = filepath.Join("..", "..")
	if output, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to build binary: %v\n%s\n", err, output)
		os.Exit(1)
	}

	os.Exit(m.Run())
}

func TestVersion(t *testing.T) {
	cmd := exec.Command(binaryPath, "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(output), "trino-super-cli") {
		t.Errorf("version output should contain 'trino-super-cli', got: %s", output)
	}
}

func TestNoArgs(t *testing.T) {
	cmd := exec.Command(binaryPath)
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit code")
	}
	if cmd.ProcessState.ExitCode() != 2 {
		t.Errorf("exit code = %d, want 2", cmd.ProcessState.ExitCode())
	}
	if !strings.Contains(string(output), "Usage:") {
		t.Errorf("output should contain 'Usage:', got: %s", output)
	}
}

func TestHelp(t *testing.T) {
	cmd := exec.Command(binaryPath, "--help")
	output, err := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 2 {
		t.Errorf("exit code = %d, want 2", cmd.ProcessState.ExitCode())
	}
	str := string(output)
	for _, want := range []string{"Required Flags", "Optional Flags", "Examples", "--host", "--user"} {
		if !strings.Contains(str, want) {
			t.Errorf("help output should contain %q", want)
		}
	}
	_ = err // --help returns exit code 2, not an error in our case
}

func TestMissingFlags(t *testing.T) {
	cmd := exec.Command(binaryPath, "--query", "SELECT 1")
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit code for missing flags")
	}
	if cmd.ProcessState.ExitCode() != 2 {
		t.Errorf("exit code = %d, want 2", cmd.ProcessState.ExitCode())
	}
	str := string(output)
	if !strings.Contains(str, "missing required configuration") {
		t.Errorf("output should mention missing configuration, got: %s", str)
	}
}

func TestUnsupportedFormat(t *testing.T) {
	cmd := exec.Command(binaryPath,
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
		"--query", "SELECT 1",
		"--format", "csv",
	)
	output, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 2 {
		t.Errorf("exit code = %d, want 2", cmd.ProcessState.ExitCode())
	}
	if !strings.Contains(string(output), "unsupported format") {
		t.Errorf("output should mention unsupported format, got: %s", output)
	}
}

func TestDDLRejection(t *testing.T) {
	cmd := exec.Command(binaryPath,
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
		"--query", "INSERT INTO t VALUES (1)",
	)
	output, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 1 {
		t.Errorf("exit code = %d, want 1", cmd.ProcessState.ExitCode())
	}
	if !strings.Contains(string(output), "Unsupported statement type") {
		t.Errorf("output should mention unsupported statement, got: %s", output)
	}
}

func TestConnectionError(t *testing.T) {
	cmd := exec.Command(binaryPath,
		"--host", "localhost",
		"--port", "59999",
		"--user", "admin",
		"--password", "secret",
		"--query", "SELECT 1",
	)
	output, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 1 {
		t.Errorf("exit code = %d, want 1", cmd.ProcessState.ExitCode())
	}
	if !strings.Contains(string(output), "connection failed") {
		t.Errorf("output should mention connection failure, got: %s", output)
	}
}

func TestSuccessfulQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "result", "type": "integer"}},
			"data":    [][]interface{}{{float64(42)}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	cmd := exec.Command(binaryPath,
		"--host", host,
		"--port", port,
		"--user", "admin",
		"--password", "secret",
		"--query", "SELECT 42 AS result",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if cmd.ProcessState.ExitCode() != 0 {
		t.Errorf("exit code = %d, want 0", cmd.ProcessState.ExitCode())
	}
	if !strings.Contains(string(output), "42") {
		t.Errorf("output should contain '42', got: %s", output)
	}
}

func TestConfigFileQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "result", "type": "integer"}},
			"data":    [][]interface{}{{float64(99)}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	// Create config file with server connection details
	dir := t.TempDir()
	configPath := dir + "/config.properties"
	os.WriteFile(configPath, []byte(fmt.Sprintf("host=%s\nport=%s\nuser=admin\npassword=secret\n", host, port)), 0644)

	cmd := exec.Command(binaryPath,
		"--config", configPath,
		"--query", "SELECT 99",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if !strings.Contains(string(output), "99") {
		t.Errorf("output should contain '99', got: %s", output)
	}
}

func TestConfigFilePartialOverride(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify the X-Trino-User header comes from the CLI flag, not the config file
		if r.Header.Get("X-Trino-User") != "flag-user" {
			t.Errorf("X-Trino-User = %q, want flag-user", r.Header.Get("X-Trino-User"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "result", "type": "integer"}},
			"data":    [][]interface{}{{float64(1)}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	// Config file has user=file-user, but CLI overrides with --user flag-user
	dir := t.TempDir()
	configPath := dir + "/config.properties"
	os.WriteFile(configPath, []byte(fmt.Sprintf("host=%s\nport=%s\nuser=file-user\npassword=secret\n", host, port)), 0644)

	cmd := exec.Command(binaryPath,
		"--config", configPath,
		"--user", "flag-user",
		"--query", "SELECT 1",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if !strings.Contains(string(output), "1") {
		t.Errorf("output should contain '1', got: %s", output)
	}
}

func TestConfigFileMissingError(t *testing.T) {
	cmd := exec.Command(binaryPath,
		"--config", "/nonexistent/config.properties",
		"--query", "SELECT 1",
	)
	output, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 2 {
		t.Errorf("exit code = %d, want 2", cmd.ProcessState.ExitCode())
	}
	if !strings.Contains(string(output), "config file not found") {
		t.Errorf("output should mention missing config, got: %s", output)
	}
}

func TestConfigFileMalformedError(t *testing.T) {
	dir := t.TempDir()
	configPath := dir + "/config.properties"
	os.WriteFile(configPath, []byte("host=localhost\nthis line is malformed\n"), 0644)

	cmd := exec.Command(binaryPath,
		"--config", configPath,
		"--query", "SELECT 1",
	)
	output, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 2 {
		t.Errorf("exit code = %d, want 2", cmd.ProcessState.ExitCode())
	}
	str := string(output)
	if !strings.Contains(str, "malformed config line") {
		t.Errorf("output should mention malformed config line, got: %s", str)
	}
	if !strings.Contains(str, ":2:") {
		t.Errorf("output should contain line number :2:, got: %s", str)
	}
}

func TestActionAndQueryMutualExclusivity(t *testing.T) {
	cmd := exec.Command(binaryPath,
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
		"--action", "list-catalogs",
		"--query", "SELECT 1",
	)
	output, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 2 {
		t.Errorf("exit code = %d, want 2", cmd.ProcessState.ExitCode())
	}
	if !strings.Contains(string(output), "mutually exclusive") {
		t.Errorf("output should mention mutually exclusive, got: %s", output)
	}
}

func TestListCatalogs_Action(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "Catalog", "type": "varchar"}},
			"data":    [][]interface{}{{"hive"}, {"iceberg"}, {"system"}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	cmd := exec.Command(binaryPath,
		"--host", host,
		"--port", port,
		"--user", "admin",
		"--password", "secret",
		"--action", "list-catalogs",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if cmd.ProcessState.ExitCode() != 0 {
		t.Errorf("exit code = %d, want 0", cmd.ProcessState.ExitCode())
	}
	str := string(output)
	if !strings.Contains(str, "Catalog") {
		t.Errorf("output should contain 'Catalog' header, got: %s", str)
	}
	if !strings.Contains(str, "hive") {
		t.Errorf("output should contain 'hive', got: %s", str)
	}
}

func TestListCatalogs_JSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "Catalog", "type": "varchar"}},
			"data":    [][]interface{}{{"hive"}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	cmd := exec.Command(binaryPath,
		"--host", host,
		"--port", port,
		"--user", "admin",
		"--password", "secret",
		"--action", "list-catalogs",
		"--format", "json",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	str := string(output)
	if !strings.Contains(str, "hive") {
		t.Errorf("JSON output should contain 'hive', got: %s", str)
	}
	if !strings.Contains(str, "Catalog") {
		t.Errorf("JSON output should contain 'Catalog' key, got: %s", str)
	}
}

func TestListSchemas_Action(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "Schema", "type": "varchar"}},
			"data":    [][]interface{}{{"default"}, {"raw"}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	cmd := exec.Command(binaryPath,
		"--host", host,
		"--port", port,
		"--user", "admin",
		"--password", "secret",
		"--action", "list-schemas",
		"--catalog", "hive",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	str := string(output)
	if !strings.Contains(str, "default") {
		t.Errorf("output should contain 'default', got: %s", str)
	}
}

func TestListSchemas_MissingCatalog(t *testing.T) {
	cmd := exec.Command(binaryPath,
		"--host", "localhost",
		"--user", "admin",
		"--password", "secret",
		"--action", "list-schemas",
	)
	output, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 1 {
		t.Errorf("exit code = %d, want 1", cmd.ProcessState.ExitCode())
	}
	if !strings.Contains(string(output), "--catalog") {
		t.Errorf("output should mention --catalog, got: %s", output)
	}
}

func TestListTables_Action(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "table_name", "type": "varchar"}, {"name": "table_type", "type": "varchar"}},
			"data":    [][]interface{}{{"users", "BASE TABLE"}, {"orders", "BASE TABLE"}, {"user_view", "VIEW"}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	cmd := exec.Command(binaryPath,
		"--host", host,
		"--port", port,
		"--user", "admin",
		"--password", "secret",
		"--action", "list-tables",
		"--catalog", "hive",
		"--schema", "default",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	str := string(output)
	if !strings.Contains(str, "users") {
		t.Errorf("output should contain 'users', got: %s", str)
	}
	if !strings.Contains(str, "VIEW") {
		t.Errorf("output should distinguish views with 'VIEW', got: %s", str)
	}
}

func TestActionWithConfigFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "Catalog", "type": "varchar"}},
			"data":    [][]interface{}{{"hive"}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	dir := t.TempDir()
	configPath := dir + "/config.properties"
	os.WriteFile(configPath, []byte(fmt.Sprintf("host=%s\nport=%s\nuser=admin\npassword=secret\n", host, port)), 0644)

	cmd := exec.Command(binaryPath,
		"--config", configPath,
		"--action", "list-catalogs",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if !strings.Contains(string(output), "hive") {
		t.Errorf("output should contain 'hive', got: %s", output)
	}
}

func TestScrapeAction(t *testing.T) {
	// Track which query we're responding to
	queryCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Read the query body to determine response
		body, _ := io.ReadAll(r.Body)
		query := strings.TrimSpace(string(body))

		switch {
		case query == "SHOW CATALOGS":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":      "q1",
				"columns": []map[string]string{{"name": "Catalog", "type": "varchar"}},
				"data":    [][]interface{}{{"hive"}},
				"stats":   map[string]interface{}{"state": "FINISHED"},
			})
		case strings.HasPrefix(query, "SHOW SCHEMAS"):
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":      "q2",
				"columns": []map[string]string{{"name": "Schema", "type": "varchar"}},
				"data":    [][]interface{}{{"default"}},
				"stats":   map[string]interface{}{"state": "FINISHED"},
			})
		case strings.Contains(query, "information_schema.tables"):
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":      "q3",
				"columns": []map[string]string{{"name": "table_name", "type": "varchar"}, {"name": "table_type", "type": "varchar"}},
				"data":    [][]interface{}{{"users", "BASE TABLE"}},
				"stats":   map[string]interface{}{"state": "FINISHED"},
			})
		case strings.HasPrefix(query, "SHOW COLUMNS"):
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":      "q4",
				"columns": []map[string]string{{"name": "Column", "type": "varchar"}, {"name": "Type", "type": "varchar"}, {"name": "Extra", "type": "varchar"}, {"name": "Comment", "type": "varchar"}},
				"data":    [][]interface{}{{"id", "integer", "", ""}, {"name", "varchar", "", ""}},
				"stats":   map[string]interface{}{"state": "FINISHED"},
			})
		default:
			queryCount++
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":      "qx",
				"columns": []map[string]string{},
				"data":    [][]interface{}{},
				"stats":   map[string]interface{}{"state": "FINISHED"},
			})
		}
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	cmd := exec.Command(binaryPath,
		"--host", host,
		"--port", port,
		"--user", "admin",
		"--password", "secret",
		"--action", "scrape",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if cmd.ProcessState.ExitCode() != 0 {
		t.Errorf("exit code = %d, want 0", cmd.ProcessState.ExitCode())
	}
	str := string(output)
	if !strings.Contains(str, "hive") {
		t.Errorf("scrape output should contain 'hive', got: %s", str)
	}
	if !strings.Contains(str, "default") {
		t.Errorf("scrape output should contain 'default' schema, got: %s", str)
	}
	if !strings.Contains(str, "users") {
		t.Errorf("scrape output should contain 'users' table, got: %s", str)
	}
	if !strings.Contains(str, "TABLE") {
		t.Errorf("scrape output should contain TABLE type, got: %s", str)
	}
}

func TestDescribeAction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "Column", "type": "varchar"}, {"name": "Type", "type": "varchar"}, {"name": "Extra", "type": "varchar"}, {"name": "Comment", "type": "varchar"}},
			"data":    [][]interface{}{{"id", "integer", "", ""}, {"name", "varchar", "", ""}, {"email", "varchar", "", ""}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	cmd := exec.Command(binaryPath,
		"--host", host,
		"--port", port,
		"--user", "admin",
		"--password", "secret",
		"--action", "describe",
		"--catalog", "hive",
		"--schema", "default",
		"--table", "users",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if cmd.ProcessState.ExitCode() != 0 {
		t.Errorf("exit code = %d, want 0", cmd.ProcessState.ExitCode())
	}
	str := string(output)
	if !strings.Contains(str, "Name") || !strings.Contains(str, "Type") {
		t.Errorf("output should contain Name and Type headers, got: %s", str)
	}
	if !strings.Contains(str, "integer") {
		t.Errorf("output should contain 'integer' type, got: %s", str)
	}
	if !strings.Contains(str, "varchar") {
		t.Errorf("output should contain 'varchar' type, got: %s", str)
	}
}

func TestEnvVarConnection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "result", "type": "integer"}},
			"data":    [][]interface{}{{float64(42)}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	cmd := exec.Command(binaryPath, "--query", "SELECT 42")
	cmd.Env = append(os.Environ(),
		"TRINO_HOST="+host,
		"TRINO_PORT="+port,
		"TRINO_USER=admin",
		"TRINO_PASSWORD=secret",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if cmd.ProcessState.ExitCode() != 0 {
		t.Errorf("exit code = %d, want 0", cmd.ProcessState.ExitCode())
	}
	if !strings.Contains(string(output), "42") {
		t.Errorf("output should contain '42', got: %s", output)
	}
}

func TestEnvVarPrecedence(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify the user comes from the CLI flag, not the env var
		if r.Header.Get("X-Trino-User") != "flag-user" {
			t.Errorf("X-Trino-User = %q, want flag-user", r.Header.Get("X-Trino-User"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "result", "type": "integer"}},
			"data":    [][]interface{}{{float64(1)}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	cmd := exec.Command(binaryPath,
		"--user", "flag-user",
		"--query", "SELECT 1",
	)
	cmd.Env = append(os.Environ(),
		"TRINO_HOST="+host,
		"TRINO_PORT="+port,
		"TRINO_USER=env-user",
		"TRINO_PASSWORD=secret",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if !strings.Contains(string(output), "1") {
		t.Errorf("output should contain '1', got: %s", output)
	}
}

func TestConfigFileWithVarExpansion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "test-query",
			"columns": []map[string]string{{"name": "result", "type": "integer"}},
			"data":    [][]interface{}{{float64(7)}},
			"stats":   map[string]interface{}{"state": "FINISHED"},
		})
	}))
	defer server.Close()

	parsed, _ := url.Parse(server.URL)
	host := parsed.Hostname()
	port := parsed.Port()

	dir := t.TempDir()
	configPath := dir + "/config.properties"
	os.WriteFile(configPath, []byte("host=${TEST_EXPAND_HOST}\nport=${TEST_EXPAND_PORT}\nuser=admin\npassword=secret\n"), 0644)

	cmd := exec.Command(binaryPath,
		"--config", configPath,
		"--query", "SELECT 7",
	)
	cmd.Env = append(os.Environ(),
		"TEST_EXPAND_HOST="+host,
		"TEST_EXPAND_PORT="+port,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v\noutput: %s", err, output)
	}
	if !strings.Contains(string(output), "7") {
		t.Errorf("output should contain '7', got: %s", output)
	}
}
