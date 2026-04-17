package trino

import (
	"encoding/json"
	"testing"
)

func TestStatementResponse_Unmarshal(t *testing.T) {
	raw := `{
		"id": "20230417_123456_00001_abcd",
		"infoUri": "http://trino:8080/ui/query.html?id=20230417_123456_00001_abcd",
		"nextUri": "http://trino:8080/v1/statement/20230417_123456_00001_abcd/0",
		"columns": [
			{"name": "column1", "type": "varchar"},
			{"name": "column2", "type": "bigint"}
		],
		"data": [["value1", 100], ["value2", 200]],
		"stats": {
			"state": "RUNNING",
			"processedRows": 2,
			"wallTimeMillis": 150
		}
	}`

	var resp StatementResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if resp.ID != "20230417_123456_00001_abcd" {
		t.Errorf("ID = %q, want %q", resp.ID, "20230417_123456_00001_abcd")
	}
	if resp.NextURI != "http://trino:8080/v1/statement/20230417_123456_00001_abcd/0" {
		t.Errorf("NextURI = %q, unexpected", resp.NextURI)
	}
	if len(resp.Columns) != 2 {
		t.Fatalf("len(Columns) = %d, want 2", len(resp.Columns))
	}
	if resp.Columns[0].Name != "column1" || resp.Columns[0].Type != "varchar" {
		t.Errorf("Column[0] = %+v, unexpected", resp.Columns[0])
	}
	if len(resp.Data) != 2 {
		t.Fatalf("len(Data) = %d, want 2", len(resp.Data))
	}
	if resp.Stats.State != "RUNNING" {
		t.Errorf("Stats.State = %q, want RUNNING", resp.Stats.State)
	}
	if resp.Stats.ProcessedRows != 2 {
		t.Errorf("Stats.ProcessedRows = %d, want 2", resp.Stats.ProcessedRows)
	}
}

func TestStatementResponse_FinalPage(t *testing.T) {
	raw := `{
		"id": "query-id",
		"infoUri": "http://trino:8080/ui/query.html",
		"columns": [{"name": "result", "type": "integer"}],
		"data": [[42]],
		"stats": {"state": "FINISHED", "processedRows": 1, "wallTimeMillis": 50}
	}`

	var resp StatementResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if resp.NextURI != "" {
		t.Errorf("Final page NextURI should be empty, got %q", resp.NextURI)
	}
	if resp.Stats.State != "FINISHED" {
		t.Errorf("State = %q, want FINISHED", resp.Stats.State)
	}
}

func TestStatementResponse_WithError(t *testing.T) {
	raw := `{
		"id": "error-query",
		"error": {
			"message": "line 1:1: mismatched input",
			"errorCode": 1,
			"errorName": "SYNTAX_ERROR",
			"errorType": "USER",
			"errorLocation": {"lineNumber": 1, "columnNumber": 1}
		},
		"stats": {"state": "FAILED"}
	}`

	var resp StatementResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if resp.Error == nil {
		t.Fatal("Error should not be nil")
	}
	if resp.Error.Message != "line 1:1: mismatched input" {
		t.Errorf("Error.Message = %q, unexpected", resp.Error.Message)
	}
	if resp.Error.ErrorCode != 1 {
		t.Errorf("Error.ErrorCode = %d, want 1", resp.Error.ErrorCode)
	}
	if resp.Error.ErrorName != "SYNTAX_ERROR" {
		t.Errorf("Error.ErrorName = %q, want SYNTAX_ERROR", resp.Error.ErrorName)
	}
	if resp.Error.ErrorLocation == nil {
		t.Fatal("Error.ErrorLocation should not be nil")
	}
	if resp.Error.ErrorLocation.LineNumber != 1 {
		t.Errorf("ErrorLocation.LineNumber = %d, want 1", resp.Error.ErrorLocation.LineNumber)
	}
	if resp.Error.ErrorLocation.ColumnNumber != 1 {
		t.Errorf("ErrorLocation.ColumnNumber = %d, want 1", resp.Error.ErrorLocation.ColumnNumber)
	}
}

func TestMapRows(t *testing.T) {
	columns := []Column{
		{Name: "name", Type: "varchar"},
		{Name: "age", Type: "bigint"},
	}
	data := [][]interface{}{
		{"Alice", float64(30)},
		{"Bob", float64(25)},
	}

	rows := mapRows(columns, data)
	if len(rows) != 2 {
		t.Fatalf("len(rows) = %d, want 2", len(rows))
	}
	if rows[0]["name"] != "Alice" {
		t.Errorf("rows[0][name] = %v, want Alice", rows[0]["name"])
	}
	if rows[0]["age"] != float64(30) {
		t.Errorf("rows[0][age] = %v, want 30", rows[0]["age"])
	}
	if rows[1]["name"] != "Bob" {
		t.Errorf("rows[1][name] = %v, want Bob", rows[1]["name"])
	}
}

func TestMapRows_EmptyData(t *testing.T) {
	columns := []Column{{Name: "name", Type: "varchar"}}
	rows := mapRows(columns, nil)
	if rows == nil {
		t.Fatal("rows should not be nil for empty data")
	}
	if len(rows) != 0 {
		t.Errorf("len(rows) = %d, want 0", len(rows))
	}
}

func TestMapRows_EmptyColumns(t *testing.T) {
	data := [][]interface{}{{"value"}}
	rows := mapRows(nil, data)
	if len(rows) != 0 {
		t.Errorf("len(rows) = %d, want 0 for nil columns", len(rows))
	}
}
