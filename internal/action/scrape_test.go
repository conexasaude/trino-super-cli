package action

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lucaspassos/trino-super-cli/internal/trino"
)

// mockClient is a test double for trino.Client that returns predetermined results per query.
type mockClient struct {
	responses map[string][]map[string]interface{}
	errors    map[string]error
}

func (m *mockClient) Execute(query string) ([]map[string]interface{}, error) {
	if err, ok := m.errors[query]; ok {
		return nil, err
	}
	if resp, ok := m.responses[query]; ok {
		return resp, nil
	}
	return []map[string]interface{}{}, nil
}

func TestScrape_SingleCatalogMultipleSchemas(t *testing.T) {
	client := &mockClient{
		responses: map[string][]map[string]interface{}{
			"SHOW CATALOGS": {
				{"Catalog": "hive"},
			},
			`SHOW SCHEMAS FROM "hive"`: {
				{"Schema": "default"},
				{"Schema": "raw"},
			},
			`SELECT table_name, table_type FROM "hive".information_schema.tables WHERE table_schema = 'default'`: {
				{"table_name": "users", "table_type": "TABLE"},
			},
			`SELECT table_name, table_type FROM "hive".information_schema.tables WHERE table_schema = 'raw'`: {
				{"table_name": "events", "table_type": "TABLE"},
			},
			`SHOW COLUMNS FROM "hive"."default"."users"`: {
				{"Column": "id", "Type": "integer"},
				{"Column": "name", "Type": "varchar"},
			},
			`SHOW COLUMNS FROM "hive"."raw"."events"`: {
				{"Column": "data", "Type": "varchar"},
			},
		},
	}

	inv, err := RunScrape(client)
	if err != nil {
		t.Fatalf("RunScrape returned error: %v", err)
	}

	if len(inv.Catalogs) != 1 {
		t.Fatalf("expected 1 catalog, got %d", len(inv.Catalogs))
	}
	if inv.Catalogs[0].Name != "hive" {
		t.Errorf("catalog name = %q, want %q", inv.Catalogs[0].Name, "hive")
	}
	if len(inv.Catalogs[0].Schemas) != 2 {
		t.Errorf("expected 2 schemas, got %d", len(inv.Catalogs[0].Schemas))
	}

	// Check default schema
	schema := inv.Catalogs[0].Schemas[0]
	if schema.Name != "default" {
		t.Errorf("schema name = %q, want %q", schema.Name, "default")
	}
	if len(schema.Tables) != 1 {
		t.Fatalf("expected 1 table, got %d", len(schema.Tables))
	}
	if schema.Tables[0].Name != "users" {
		t.Errorf("table name = %q, want %q", schema.Tables[0].Name, "users")
	}
	if len(schema.Tables[0].Columns) != 2 {
		t.Errorf("expected 2 columns, got %d", len(schema.Tables[0].Columns))
	}
	if len(inv.Warnings) != 0 {
		t.Errorf("expected no warnings, got %d: %v", len(inv.Warnings), inv.Warnings)
	}
}

func TestScrape_PermissionErrorContinues(t *testing.T) {
	client := &mockClient{
		responses: map[string][]map[string]interface{}{
			"SHOW CATALOGS": {
				{"Catalog": "hive"},
				{"Catalog": "secret"},
			},
			`SHOW SCHEMAS FROM "hive"`: {
				{"Schema": "default"},
			},
			`SELECT table_name, table_type FROM "hive".information_schema.tables WHERE table_schema = 'default'`: {},
		},
		errors: map[string]error{
			`SHOW SCHEMAS FROM "secret"`: &trino.ConnectionError{Err: fmt.Errorf("access denied")},
		},
	}

	inv, err := RunScrape(client)
	if err != nil {
		t.Fatalf("RunScrape should not fail on permission errors: %v", err)
	}

	if len(inv.Catalogs) != 2 {
		t.Fatalf("expected 2 catalogs, got %d", len(inv.Catalogs))
	}

	// secret catalog should have no schemas but still be present
	if inv.Catalogs[1].Name != "secret" {
		t.Errorf("second catalog = %q, want %q", inv.Catalogs[1].Name, "secret")
	}
	if len(inv.Catalogs[1].Schemas) != 0 {
		t.Errorf("secret catalog should have no schemas due to error, got %d", len(inv.Catalogs[1].Schemas))
	}

	// Should have a warning for secret catalog
	if len(inv.Warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(inv.Warnings), inv.Warnings)
	}
	if !strings.Contains(inv.Warnings[0], "secret") {
		t.Errorf("warning should mention 'secret', got: %s", inv.Warnings[0])
	}
}

func TestScrape_EmptyCatalog(t *testing.T) {
	client := &mockClient{
		responses: map[string][]map[string]interface{}{
			"SHOW CATALOGS": {
				{"Catalog": "empty_cat"},
			},
			`SHOW SCHEMAS FROM "empty_cat"`: {},
		},
	}

	inv, err := RunScrape(client)
	if err != nil {
		t.Fatalf("RunScrape returned error: %v", err)
	}

	if len(inv.Catalogs) != 1 {
		t.Fatalf("expected 1 catalog, got %d", len(inv.Catalogs))
	}
	if len(inv.Catalogs[0].Schemas) != 0 {
		t.Errorf("empty catalog should have 0 schemas, got %d", len(inv.Catalogs[0].Schemas))
	}
}
