package trino

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExecute_SinglePage(t *testing.T) {
	response := StatementResponse{
		ID:      "test-query-id",
		InfoURI: "http://localhost/ui/query.html?id=test",
		Columns: []Column{{Name: "name", Type: "varchar"}, {Name: "age", Type: "bigint"}},
		Data:    [][]interface{}{{"Alice", float64(30)}, {"Bob", float64(25)}},
		Stats:   QueryStats{State: "FINISHED"},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verifyCommonHeaders(t, r)
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/statement" {
			t.Errorf("expected /v1/statement, got %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(response) //nolint:errcheck
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "secret", "", "", false, 60)
	result, err := client.Execute("SELECT name, age FROM users")
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(result))
	}
	if result[0]["name"] != "Alice" {
		t.Errorf("row 0 name = %v, want Alice", result[0]["name"])
	}
	if result[1]["age"] != float64(25) {
		t.Errorf("row 1 age = %v, want 25", result[1]["age"])
	}
}

func TestExecute_PaginatedResponse(t *testing.T) {
	page := 0
	columns := []Column{{Name: "col1", Type: "varchar"}}
	var serverURL string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verifyCommonHeaders(t, r)
		if page == 0 {
			resp := StatementResponse{
				ID:      "paginated-query",
				NextURI: serverURL + "/v1/statement/next/1",
				Columns: columns,
				Data:    [][]interface{}{{"row1"}},
				Stats:   QueryStats{State: "RUNNING"},
			}
			page++
			json.NewEncoder(w).Encode(resp) //nolint:errcheck
		} else {
			resp := StatementResponse{
				ID:      "paginated-query",
				Columns: columns,
				Data:    [][]interface{}{{"row2"}},
				Stats:   QueryStats{State: "FINISHED"},
			}
			json.NewEncoder(w).Encode(resp) //nolint:errcheck
		}
	}))
	serverURL = server.URL
	defer server.Close()
	defer server.Close()

	client := NewClient(server.URL, "admin", "secret", "", "", false, 60)
	result, err := client.Execute("SELECT col1 FROM table")
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 rows (paginated), got %d", len(result))
	}
	if result[0]["col1"] != "row1" {
		t.Errorf("row 0 = %v, want row1", result[0]["col1"])
	}
	if result[1]["col1"] != "row2" {
		t.Errorf("row 1 = %v, want row2", result[1]["col1"])
	}
}

func TestExecute_EmptyResultSet(t *testing.T) {
	response := StatementResponse{
		ID:      "empty-query",
		Columns: []Column{{Name: "name", Type: "varchar"}},
		Data:    [][]interface{}{},
		Stats:   QueryStats{State: "FINISHED"},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(response) //nolint:errcheck
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "secret", "", "", false, 60)
	result, err := client.Execute("SELECT name FROM empty_table")
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if len(result) != 0 {
		t.Fatalf("expected 0 rows for empty result, got %d", len(result))
	}
}

func TestExecute_DDLRejected(t *testing.T) {
	client := NewClient("http://localhost:8080", "admin", "secret", "", "", false, 60)
	_, err := client.Execute("INSERT INTO table VALUES (1)")
	if err == nil {
		t.Fatal("expected error for DDL statement")
	}
	if _, ok := err.(*UnsupportedStatementError); !ok {
		t.Fatalf("expected *UnsupportedStatementError, got %T", err)
	}
}

func TestExecute_AuthError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(StatementResponse{ //nolint:errcheck
			Error: &QueryError{Message: "Access Denied", ErrorCode: 401, ErrorName: "UNAUTHORIZED"},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "wrong", "", "", false, 60)
	_, err := client.Execute("SELECT 1")
	if err == nil {
		t.Fatal("expected error for auth failure")
	}
	if _, ok := err.(*AuthError); !ok {
		t.Fatalf("expected *AuthError, got %T", err)
	}
}

func TestExecute_QueryError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(StatementResponse{ //nolint:errcheck
			Error: &QueryError{
				Message:       "line 1:1: mismatched input",
				ErrorCode:     1,
				ErrorName:     "SYNTAX_ERROR",
				ErrorType:     "USER",
				ErrorLocation: &ErrorLocation{LineNumber: 1, ColumnNumber: 1},
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "secret", "", "", false, 60)
	_, err := client.Execute("SELEC 1")
	if err == nil {
		t.Fatal("expected error for syntax error")
	}
	if _, ok := err.(*QueryErrorDetail); !ok {
		t.Fatalf("expected *QueryErrorDetail, got %T", err)
	}
	if !strings.Contains(err.Error(), "line 1, column 1") {
		t.Errorf("error should contain location info, got: %s", err.Error())
	}
}

func TestExecute_CatalogAndSchemaHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Trino-Catalog"); got != "hive" {
			t.Errorf("X-Trino-Catalog = %q, want %q", got, "hive")
		}
		if got := r.Header.Get("X-Trino-Schema"); got != "default" {
			t.Errorf("X-Trino-Schema = %q, want %q", got, "default")
		}
		json.NewEncoder(w).Encode(StatementResponse{ //nolint:errcheck
			Columns: []Column{{Name: "result", Type: "integer"}},
			Data:    [][]interface{}{{float64(1)}},
			Stats:   QueryStats{State: "FINISHED"},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "secret", "hive", "default", false, 60)
	_, err := client.Execute("SELECT 1")
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
}

func verifyCommonHeaders(t *testing.T, r *http.Request) {
	t.Helper()
	if got := r.Header.Get("Content-Type"); got != "text/plain" {
		t.Errorf("Content-Type = %q, want %q", got, "text/plain")
	}
	if got := r.Header.Get("X-Trino-User"); got != "admin" {
		t.Errorf("X-Trino-User = %q, want %q", got, "admin")
	}
	if got := r.Header.Get("X-Trino-Source"); got != "trino-super-cli" {
		t.Errorf("X-Trino-Source = %q, want %q", got, "trino-super-cli")
	}
	auth := r.Header.Get("Authorization")
	expected := "Basic " + base64.StdEncoding.EncodeToString([]byte("admin:secret"))
	if auth != expected {
		t.Errorf("Authorization = %q, want %q", auth, expected)
	}
}

func TestIsDDLorDML_TruePositives(t *testing.T) {
	tests := []struct{ query string }{
		{"INSERT INTO t VALUES (1)"},
		{"UPDATE t SET x = 1"},
		{"DELETE FROM t"},
		{"CREATE TABLE t (x int)"},
		{"DROP TABLE t"},
		{"ALTER TABLE t ADD COLUMN x int"},
		{"  DELETE FROM t"},
		{"insert into t values (1)"},
	}
	for _, tt := range tests {
		if !isDDLorDML(tt.query) {
			t.Errorf("isDDLorDML(%q) = false, want true", tt.query)
		}
	}
}

func TestIsDDLorDML_FalsePositives(t *testing.T) {
	tests := []struct{ query string }{
		{"SELECT * FROM deleted_items"},
		{"SELECT * FROM alter_ego"},
		{"SELECT * FROM create_date"},
		{"SELECT * FROM drop_down"},
		{"SELECT * FROM updates"},
		{"SELECT * FROM inserted_rows"},
	}
	for _, tt := range tests {
		if isDDLorDML(tt.query) {
			t.Errorf("isDDLorDML(%q) = true, want false", tt.query)
		}
	}
}

func TestUnsupportedStatementError_EmptyQuery(t *testing.T) {
	err := &UnsupportedStatementError{Query: ""}
	msg := err.Error()
	if msg != "Unsupported statement type: unknown" {
		t.Errorf("Error() = %q, want %q", msg, "Unsupported statement type: unknown")
	}
}

func TestUnsupportedStatementError_WhitespaceQuery(t *testing.T) {
	err := &UnsupportedStatementError{Query: "   "}
	msg := err.Error()
	if msg != "Unsupported statement type: unknown" {
		t.Errorf("Error() = %q, want %q", msg, "Unsupported statement type: unknown")
	}
}

func TestExecute_PaginationLimitExceeded(t *testing.T) {
	page := 0
	columns := []Column{{Name: "col1", Type: "varchar"}}
	var serverURL string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := StatementResponse{
			ID:      "paginated-query",
			NextURI: serverURL + "/v1/statement/next/" + string(rune('0'+page%10)),
			Columns: columns,
			Data:    [][]interface{}{{"row"}},
			Stats:   QueryStats{State: "RUNNING"},
		}
		page++
		json.NewEncoder(w).Encode(resp)
	}))
	serverURL = server.URL
	defer server.Close()

	client := NewClient(server.URL, "admin", "secret", "", "", false, 60)
	_, err := client.Execute("SELECT col1 FROM huge_table")
	if err == nil {
		t.Fatal("expected error when pagination limit exceeded")
	}
	if !strings.Contains(err.Error(), "maximum page limit") {
		t.Errorf("error should mention page limit, got: %s", err.Error())
	}
}

func TestNewClient_TimeoutSet(t *testing.T) {
	client := NewClient("http://localhost:8080", "admin", "secret", "", "", false, 30)
	if client.httpClient.Timeout != 30e9 { // 30 seconds in nanoseconds
		t.Errorf("httpClient.Timeout = %v, want 30s", client.httpClient.Timeout)
	}
}

func TestSetAccessToken_UsesBearerAuth(t *testing.T) {
	response := StatementResponse{
		Columns: []Column{{Name: "x", Type: "bigint"}},
		Data:    [][]interface{}{{float64(1)}},
		Stats:   QueryStats{State: "FINISHED"},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer mytoken" {
			t.Errorf("Authorization = %q, want %q", auth, "Bearer mytoken")
		}
		json.NewEncoder(w).Encode(response) //nolint:errcheck
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "", "", "", false, 60)
	client.SetAccessToken("mytoken", nil)
	_, err := client.Execute("SELECT 1")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
}

func TestSetAccessToken_BasicAuthWhenNoToken(t *testing.T) {
	response := StatementResponse{
		Columns: []Column{{Name: "x", Type: "bigint"}},
		Data:    [][]interface{}{{float64(1)}},
		Stats:   QueryStats{State: "FINISHED"},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		expected := "Basic " + base64.StdEncoding.EncodeToString([]byte("admin:secret"))
		if auth != expected {
			t.Errorf("Authorization = %q, want Basic auth", auth)
		}
		json.NewEncoder(w).Encode(response) //nolint:errcheck
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "secret", "", "", false, 60)
	_, err := client.Execute("SELECT 1")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
}

func TestExecute_401TriggersRefreshAndRetry(t *testing.T) {
	attempts := 0
	refreshCalled := false
	response := StatementResponse{
		Columns: []Column{{Name: "x", Type: "bigint"}},
		Data:    [][]interface{}{{float64(1)}},
		Stats:   QueryStats{State: "FINISHED"},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(response) //nolint:errcheck
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "", "", "", false, 60)
	client.SetAccessToken("expiredtoken", func() (string, error) {
		refreshCalled = true
		return "newtoken", nil
	})

	_, err := client.Execute("SELECT 1")
	if err != nil {
		t.Fatalf("Execute after refresh should succeed, got: %v", err)
	}
	if !refreshCalled {
		t.Error("expected tokenRefresher to be called on 401")
	}
	if attempts != 2 {
		t.Errorf("expected 2 attempts (original + retry), got %d", attempts)
	}
}

func TestExecute_401AfterRefreshReturnsAuthError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "", "", "", false, 60)
	client.SetAccessToken("expiredtoken", func() (string, error) {
		return "newtoken", nil
	})

	_, err := client.Execute("SELECT 1")
	if err == nil {
		t.Fatal("expected AuthError after double 401")
	}
	if _, ok := err.(*AuthError); !ok {
		t.Errorf("expected *AuthError, got %T: %v", err, err)
	}
}
