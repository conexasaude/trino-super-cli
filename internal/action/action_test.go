package action

import (
	"strings"
	"testing"
)

func TestQuoteIdent(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hive", `"hive"`},
		{"public data", `"public data"`},
		{`test"cat`, `"test""cat"`},
		{"my; DROP TABLE x;--", `"my; DROP TABLE x;--"`},
		{"", `""`},
	}
	for _, tt := range tests {
		got := quoteIdent(tt.input)
		if got != tt.want {
			t.Errorf("quoteIdent(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestQuoteLit(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"default", "'default'"},
		{"it's here", "'it''s here'"},
		{"", "''"},
		{"normal_value", "'normal_value'"},
	}
	for _, tt := range tests {
		got := quoteLit(tt.input)
		if got != tt.want {
			t.Errorf("quoteLit(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestParseActionType_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  ActionType
	}{
		{"list-catalogs", ListCatalogs},
		{"list-schemas", ListSchemas},
		{"list-tables", ListTables},
		{"describe", Describe},
		{"scrape", Scrape},
	}
	for _, tt := range tests {
		got, err := ParseActionType(tt.input)
		if err != nil {
			t.Errorf("ParseActionType(%q) returned error: %v", tt.input, err)
		}
		if got != tt.want {
			t.Errorf("ParseActionType(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestParseActionType_Invalid(t *testing.T) {
	_, err := ParseActionType("invalid-action")
	if err == nil {
		t.Fatal("expected error for invalid action")
	}
	if !strings.Contains(err.Error(), "unknown action") {
		t.Errorf("error should mention unknown action, got: %s", err.Error())
	}
}

func TestGenerateSQL_ListCatalogs(t *testing.T) {
	sql, err := GenerateSQL(ListCatalogs, "", "", "")
	if err != nil {
		t.Fatalf("GenerateSQL returned error: %v", err)
	}
	if sql != "SHOW CATALOGS" {
		t.Errorf("SQL = %q, want %q", sql, "SHOW CATALOGS")
	}
}

func TestGenerateSQL_ListSchemas(t *testing.T) {
	sql, err := GenerateSQL(ListSchemas, "hive", "", "")
	if err != nil {
		t.Fatalf("GenerateSQL returned error: %v", err)
	}
	want := `SHOW SCHEMAS FROM "hive"`
	if sql != want {
		t.Errorf("SQL = %q, want %q", sql, want)
	}
}

func TestGenerateSQL_ListSchemas_SpecialChars(t *testing.T) {
	sql, err := GenerateSQL(ListSchemas, `my; DROP TABLE x;--`, "", "")
	if err != nil {
		t.Fatalf("GenerateSQL returned error: %v", err)
	}
	want := `SHOW SCHEMAS FROM "my; DROP TABLE x;--"`
	if sql != want {
		t.Errorf("SQL = %q, want %q", sql, want)
	}
}

func TestGenerateSQL_ListTables(t *testing.T) {
	sql, err := GenerateSQL(ListTables, "hive", "default", "")
	if err != nil {
		t.Fatalf("GenerateSQL returned error: %v", err)
	}
	want := `SELECT table_name, table_type, table_comment FROM "hive".information_schema.tables WHERE table_schema = 'default'`
	if sql != want {
		t.Errorf("SQL = %q, want %q", sql, want)
	}
}

func TestGenerateSQL_ListTables_SpecialChars(t *testing.T) {
	sql, err := GenerateSQL(ListTables, "hive", "it's a schema", "")
	if err != nil {
		t.Fatalf("GenerateSQL returned error: %v", err)
	}
	want := `SELECT table_name, table_type, table_comment FROM "hive".information_schema.tables WHERE table_schema = 'it''s a schema'`
	if sql != want {
		t.Errorf("SQL = %q, want %q", sql, want)
	}
}

func TestGenerateSQL_Describe(t *testing.T) {
	sql, err := GenerateSQL(Describe, "hive", "default", "users")
	if err != nil {
		t.Fatalf("GenerateSQL returned error: %v", err)
	}
	want := `SHOW COLUMNS FROM "hive"."default"."users"`
	if sql != want {
		t.Errorf("SQL = %q, want %q", sql, want)
	}
}

func TestValidateParams_ListCatalogs(t *testing.T) {
	if err := ValidateParams(ListCatalogs, "", "", ""); err != nil {
		t.Errorf("list-catalogs should not require params, got: %v", err)
	}
}

func TestValidateParams_ListSchemasMissingCatalog(t *testing.T) {
	err := ValidateParams(ListSchemas, "", "", "")
	if err == nil {
		t.Fatal("expected error when catalog is missing")
	}
	if !strings.Contains(err.Error(), "--catalog") {
		t.Errorf("error should mention --catalog, got: %s", err.Error())
	}
}

func TestValidateParams_ListTablesMissingSchema(t *testing.T) {
	err := ValidateParams(ListTables, "hive", "", "")
	if err == nil {
		t.Fatal("expected error when schema is missing")
	}
	if !strings.Contains(err.Error(), "--schema") {
		t.Errorf("error should mention --schema, got: %s", err.Error())
	}
}

func TestValidateParams_DescribeMissingTable(t *testing.T) {
	err := ValidateParams(Describe, "hive", "default", "")
	if err == nil {
		t.Fatal("expected error when table is missing")
	}
	if !strings.Contains(err.Error(), "--table") {
		t.Errorf("error should mention --table, got: %s", err.Error())
	}
}

func TestValidateParams_DescribeMissingCatalog(t *testing.T) {
	err := ValidateParams(Describe, "", "default", "users")
	if err == nil {
		t.Fatal("expected error when catalog is missing")
	}
	if !strings.Contains(err.Error(), "--catalog") {
		t.Errorf("error should mention --catalog, got: %s", err.Error())
	}
}

func TestValidateParams_DescribeMissingSchema(t *testing.T) {
	err := ValidateParams(Describe, "hive", "", "users")
	if err == nil {
		t.Fatal("expected error when schema is missing")
	}
	if !strings.Contains(err.Error(), "--schema") {
		t.Errorf("error should mention --schema, got: %s", err.Error())
	}
}

func TestNormalizeColumns_DescribePreservesComment(t *testing.T) {
	input := []map[string]interface{}{
		{
			"Column": "id",
			"Type":   "integer",
			"Extra":  "",
			"Comment": "user identifier",
		},
		{
			"Column":  "name",
			"Type":    "varchar",
			"Extra":   "",
			"Comment": "",
		},
	}

	result := normalizeColumns(input, Describe)

	// Check first row
	if result[0]["Name"] != "id" {
		t.Errorf("row 0 Name = %v, want id", result[0]["Name"])
	}
	if result[0]["Type"] != "integer" {
		t.Errorf("row 0 Type = %v, want integer", result[0]["Type"])
	}
	if result[0]["Comment"] != "user identifier" {
		t.Errorf("row 0 Comment = %v, want 'user identifier'", result[0]["Comment"])
	}
	if _, ok := result[0]["Column"]; ok {
		t.Error("row 0 should not have Column key (should be renamed to Name)")
	}
	if _, ok := result[0]["Extra"]; ok {
		t.Error("row 0 should not have Extra key (should be deleted)")
	}

	// Check second row (empty comment)
	if result[1]["Comment"] != "" {
		t.Errorf("row 1 Comment = %v, want empty string", result[1]["Comment"])
	}
}

func TestNormalizeColumns_ListTablesPreservesComment(t *testing.T) {
	input := []map[string]interface{}{
		{
			"table_name":    "users",
			"table_type":    "BASE TABLE",
			"table_comment": "user accounts",
		},
		{
			"table_name":    "orders",
			"table_type":    "BASE TABLE",
			"table_comment": "",
		},
	}

	result := normalizeColumns(input, ListTables)

	// Check first row
	if result[0]["Name"] != "users" {
		t.Errorf("row 0 Name = %v, want users", result[0]["Name"])
	}
	if result[0]["Type"] != "BASE TABLE" {
		t.Errorf("row 0 Type = %v, want BASE TABLE", result[0]["Type"])
	}
	if result[0]["Comment"] != "user accounts" {
		t.Errorf("row 0 Comment = %v, want 'user accounts'", result[0]["Comment"])
	}
	if _, ok := result[0]["table_name"]; ok {
		t.Error("row 0 should not have table_name key (should be renamed to Name)")
	}
	if _, ok := result[0]["table_type"]; ok {
		t.Error("row 0 should not have table_type key (should be renamed to Type)")
	}
	if _, ok := result[0]["table_comment"]; ok {
		t.Error("row 0 should not have table_comment key (should be renamed to Comment)")
	}

	// Check second row (empty comment)
	if result[1]["Comment"] != "" {
		t.Errorf("row 1 Comment = %v, want empty string", result[1]["Comment"])
	}
}

func TestNormalizeColumns_NilCommentBecomesEmpty(t *testing.T) {
	t.Run("list-tables nil table_comment", func(t *testing.T) {
		input := []map[string]interface{}{
			{
				"table_name":    "users",
				"table_type":    "BASE TABLE",
				"table_comment": nil,
			},
		}
		result := normalizeColumns(input, ListTables)
		if result[0]["Comment"] != "" {
			t.Errorf("nil table_comment should become empty string, got: %v", result[0]["Comment"])
		}
	})

	t.Run("describe nil Comment", func(t *testing.T) {
		input := []map[string]interface{}{
			{
				"Column": "id",
				"Type":   "integer",
				"Extra":  "",
				"Comment": nil,
			},
		}
		result := normalizeColumns(input, Describe)
		if result[0]["Comment"] != "" {
			t.Errorf("nil Comment should become empty string, got: %v", result[0]["Comment"])
		}
	})
}
