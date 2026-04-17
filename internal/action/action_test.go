package action

import (
	"strings"
	"testing"
)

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
	if sql != "SHOW SCHEMAS FROM hive" {
		t.Errorf("SQL = %q, want %q", sql, "SHOW SCHEMAS FROM hive")
	}
}

func TestGenerateSQL_ListTables(t *testing.T) {
	sql, err := GenerateSQL(ListTables, "hive", "default", "")
	if err != nil {
		t.Fatalf("GenerateSQL returned error: %v", err)
	}
	want := "SELECT table_name, table_type FROM hive.information_schema.tables WHERE table_schema = 'default'"
	if sql != want {
		t.Errorf("SQL = %q, want %q", sql, want)
	}
}

func TestGenerateSQL_Describe(t *testing.T) {
	sql, err := GenerateSQL(Describe, "hive", "default", "users")
	if err != nil {
		t.Fatalf("GenerateSQL returned error: %v", err)
	}
	if sql != "SHOW COLUMNS FROM hive.default.users" {
		t.Errorf("SQL = %q, want %q", sql, "SHOW COLUMNS FROM hive.default.users")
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
