package formatter

import (
	"strings"
	"testing"

	"github.com/lucaspassos/trino-super-cli/internal/action"
)

func TestFormatTable_SingleColumn(t *testing.T) {
	data := []map[string]interface{}{
		{"Catalog": "hive"},
		{"Catalog": "iceberg"},
		{"Catalog": "system"},
	}
	out := FormatTable(data)
	if !strings.Contains(out, "Catalog") {
		t.Errorf("table should contain header 'Catalog', got: %s", out)
	}
	if !strings.Contains(out, "hive") {
		t.Errorf("table should contain 'hive', got: %s", out)
	}
}

func TestFormatTable_MultipleColumns(t *testing.T) {
	data := []map[string]interface{}{
		{"Name": "users", "Type": "TABLE"},
		{"Name": "orders", "Type": "TABLE"},
		{"Name": "user_view", "Type": "VIEW"},
	}
	out := FormatTable(data)
	if !strings.Contains(out, "Name") || !strings.Contains(out, "Type") {
		t.Errorf("table should contain both headers, got: %s", out)
	}
	if !strings.Contains(out, "VIEW") {
		t.Errorf("table should contain 'VIEW', got: %s", out)
	}
}

func TestFormatTable_EmptyInput(t *testing.T) {
	out := FormatTable([]map[string]interface{}{})
	if out != "" {
		t.Errorf("empty input should produce empty output, got: %q", out)
	}
}

func TestFormatJSON_SingleRow(t *testing.T) {
	data := []map[string]interface{}{
		{"Catalog": "hive"},
	}
	out := FormatJSON(data)
	if !strings.Contains(out, "hive") {
		t.Errorf("JSON should contain 'hive', got: %s", out)
	}
	if !strings.HasPrefix(out, "[") {
		t.Errorf("JSON should start with '[', got: %s", out)
	}
}

func TestFormatJSON_EmptyInput(t *testing.T) {
	out := FormatJSON([]map[string]interface{}{})
	if out != "[]" {
		t.Errorf("empty JSON should be '[]', got: %q", out)
	}
}

func TestFormatTable_ValuesAligned(t *testing.T) {
	data := []map[string]interface{}{
		{"Name": "short", "Type": "TABLE"},
		{"Name": "very_long_name", "Type": "VIEW"},
	}
	out := FormatTable(data)
	lines := strings.Split(out, "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines (header + 2 data), got %d: %s", len(lines), out)
	}
	// "very_long_name" is longer than "short", so Type column should be aligned
	for _, line := range lines[1:] {
		if !strings.Contains(line, "TABLE") && !strings.Contains(line, "VIEW") {
			t.Errorf("data row should contain type: %s", line)
		}
	}
}

func TestFormatScrapeTable(t *testing.T) {
	inv := &action.ClusterInventory{
		Catalogs: []action.CatalogEntry{
			{
				Name: "hive",
				Schemas: []action.SchemaEntry{
					{
						Name: "default",
						Tables: []action.TableEntry{
							{
								Name: "users",
								Type: "TABLE",
								Columns: []action.ColumnEntry{
									{Name: "id", Type: "integer"},
									{Name: "name", Type: "varchar"},
								},
							},
						},
					},
				},
			},
		},
	}
	out := FormatScrapeTable(inv)
	if !strings.Contains(out, "hive") {
		t.Errorf("should contain catalog 'hive', got: %s", out)
	}
	if !strings.Contains(out, "  default") {
		t.Errorf("schema should be indented 2 spaces, got: %s", out)
	}
	if !strings.Contains(out, "    users (TABLE)") {
		t.Errorf("table should be indented 4 spaces with type, got: %s", out)
	}
	if !strings.Contains(out, "      id: integer") {
		t.Errorf("column should be indented 6 spaces with type, got: %s", out)
	}
}

func TestFormatScrapeJSON(t *testing.T) {
	inv := &action.ClusterInventory{
		Catalogs: []action.CatalogEntry{
			{Name: "hive", Schemas: []action.SchemaEntry{}},
		},
		Warnings: []string{"test warning"},
	}
	out := FormatScrapeJSON(inv)
	if !strings.Contains(out, "hive") {
		t.Errorf("JSON should contain 'hive', got: %s", out)
	}
	if !strings.Contains(out, "test warning") {
		t.Errorf("JSON should contain warnings, got: %s", out)
	}
}

func TestSortedKeys_CommentLast(t *testing.T) {
	m := map[string]interface{}{
		"Comment": "some comment",
		"Name":    "users",
		"Type":    "BASE TABLE",
	}
	keys := sortedKeys(m)

	// Comment should be the last key
	if len(keys) != 3 {
		t.Fatalf("expected 3 keys, got %d: %v", len(keys), keys)
	}
	if keys[len(keys)-1] != "Comment" {
		t.Errorf("Comment should be last key, got order: %v", keys)
	}

	// Other keys should be alphabetically sorted before Comment
	if keys[0] != "Name" || keys[1] != "Type" {
		t.Errorf("keys before Comment should be sorted alphabetically, got: %v", keys)
	}
}

func TestSortedKeys_NoComment(t *testing.T) {
	m := map[string]interface{}{
		"Catalog": "hive",
		"Schema":  "default",
	}
	keys := sortedKeys(m)

	if len(keys) != 2 {
		t.Fatalf("expected 2 keys, got %d: %v", len(keys), keys)
	}
	if keys[0] != "Catalog" || keys[1] != "Schema" {
		t.Errorf("keys without Comment should be sorted alphabetically, got: %v", keys)
	}
}
