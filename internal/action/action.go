package action

import (
	"fmt"
	"strings"
)

// quoteIdent wraps an SQL identifier in double quotes, escaping embedded double quotes by doubling them.
func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// quoteLit wraps an SQL string literal in single quotes, escaping embedded single quotes by doubling them.
func quoteLit(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// ActionType represents a discovery action the CLI can perform.
type ActionType string

const (
	ListCatalogs ActionType = "list-catalogs"
	ListSchemas  ActionType = "list-schemas"
	ListTables   ActionType = "list-tables"
	Describe     ActionType = "describe"
	Scrape       ActionType = "scrape"
)

var validActions = map[string]ActionType{
	"list-catalogs": ListCatalogs,
	"list-schemas":  ListSchemas,
	"list-tables":   ListTables,
	"describe":      Describe,
	"scrape":        Scrape,
}

// ParseActionType validates and returns an ActionType from a string.
func ParseActionType(s string) (ActionType, error) {
	if at, ok := validActions[s]; ok {
		return at, nil
	}
	valid := make([]string, 0, len(validActions))
	for k := range validActions {
		valid = append(valid, k)
	}
	return "", fmt.Errorf("unknown action %q: valid actions are %s", s, strings.Join(valid, ", "))
}

// ValidateParams checks that required parameters are present for the given action.
func ValidateParams(action ActionType, catalog, schema, table string) error {
	switch action {
	case ListCatalogs, Scrape:
		// No additional params required
		return nil
	case ListSchemas:
		if catalog == "" {
			return fmt.Errorf("action %q requires --catalog flag", action)
		}
		return nil
	case ListTables:
		if catalog == "" {
			return fmt.Errorf("action %q requires --catalog flag", action)
		}
		if schema == "" {
			return fmt.Errorf("action %q requires --schema flag", action)
		}
		return nil
	case Describe:
		if catalog == "" {
			return fmt.Errorf("action %q requires --catalog flag", action)
		}
		if schema == "" {
			return fmt.Errorf("action %q requires --schema flag", action)
		}
		if table == "" {
			return fmt.Errorf("action %q requires --table flag", action)
		}
		return nil
	default:
		return fmt.Errorf("unknown action: %s", action)
	}
}

// GenerateSQL returns the SQL query for the given action and parameters.
func GenerateSQL(action ActionType, catalog, schema, table string) (string, error) {
	switch action {
	case ListCatalogs:
		return "SHOW CATALOGS", nil
	case ListSchemas:
		return fmt.Sprintf("SHOW SCHEMAS FROM %s", quoteIdent(catalog)), nil
	case ListTables:
		return fmt.Sprintf(
			"SELECT table_name, table_type, table_comment FROM %s.information_schema.tables WHERE table_schema = %s",
			quoteIdent(catalog), quoteLit(schema),
		), nil
	case Describe:
		return fmt.Sprintf("SHOW COLUMNS FROM %s.%s.%s", quoteIdent(catalog), quoteIdent(schema), quoteIdent(table)), nil
	default:
		return "", fmt.Errorf("GenerateSQL not supported for action %q", action)
	}
}

// QueryExecutor is an interface for executing SQL queries.
type QueryExecutor interface {
	Execute(query string) ([]map[string]interface{}, error)
}

// ExecuteAction runs a single-query action and returns the result rows.
func ExecuteAction(action ActionType, catalog, schema, table string, client QueryExecutor) ([]map[string]interface{}, error) {
	if err := ValidateParams(action, catalog, schema, table); err != nil {
		return nil, err
	}

	sql, err := GenerateSQL(action, catalog, schema, table)
	if err != nil {
		return nil, err
	}

	result, err := client.Execute(sql)
	if err != nil {
		return nil, err
	}

	// Normalize column names for cleaner output
	result = normalizeColumns(result, action)
	return result, nil
}

// normalizeColumns renames result columns to consistent names.
func normalizeColumns(data []map[string]interface{}, action ActionType) []map[string]interface{} {
	switch action {
	case ListTables:
		// Rename table_name → Name, table_type → Type, table_comment → Comment
		for _, row := range data {
			if v, ok := row["table_name"]; ok {
				row["Name"] = v
				delete(row, "table_name")
			}
			if v, ok := row["table_type"]; ok {
				row["Type"] = v
				delete(row, "table_type")
			}
			if v, ok := row["table_comment"]; ok {
				row["Comment"] = ""
				if v != nil {
					row["Comment"] = v
				}
				delete(row, "table_comment")
			}
		}
	case Describe:
		// Rename Column → Name, Type stays as Type; drop Extra
		for _, row := range data {
			if v, ok := row["Column"]; ok {
				row["Name"] = v
				delete(row, "Column")
			}
			delete(row, "Extra")
			if row["Comment"] == nil {
				row["Comment"] = ""
			}
		}
	}
	return data
}
