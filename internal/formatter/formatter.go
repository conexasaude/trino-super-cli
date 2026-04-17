package formatter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/lucaspassos/trino-super-cli/internal/action"
)

// FormatJSON formats data as a pretty-printed JSON array.
func FormatJSON(data []map[string]interface{}) string {
	if len(data) == 0 {
		return "[]"
	}
	out, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Sprintf("error formatting JSON: %v", err)
	}
	return string(out)
}

// FormatTable formats data as an aligned table using tabwriter.
// Column headers are extracted from the first row's keys (sorted alphabetically).
func FormatTable(data []map[string]interface{}) string {
	if len(data) == 0 {
		return ""
	}

	// Extract column names from first row, sorted for consistent ordering
	cols := sortedKeys(data[0])

	var buf bytes.Buffer
	tw := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)

	// Header row
	fmt.Fprintln(tw, strings.Join(cols, "\t"))

	// Data rows
	for _, row := range data {
		vals := make([]string, len(cols))
		for i, col := range cols {
			vals[i] = fmt.Sprintf("%v", row[col])
		}
		fmt.Fprintln(tw, strings.Join(vals, "\t"))
	}

	tw.Flush()
	return strings.TrimRight(buf.String(), "\n")
}

// sortedKeys returns the keys of a map[string]interface{} in sorted order,
// with "Comment" placed last.
func sortedKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	var comment bool
	for k := range m {
		if k == "Comment" {
			comment = true
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if comment {
		keys = append(keys, "Comment")
	}
	return keys
}

// FormatScrapeTable formats a ClusterInventory as a nested indented hierarchy.
func FormatScrapeTable(inv *action.ClusterInventory) string {
	var buf strings.Builder
	for _, cat := range inv.Catalogs {
		buf.WriteString(cat.Name)
		buf.WriteByte('\n')
		for _, schema := range cat.Schemas {
			buf.WriteString("  ")
			buf.WriteString(schema.Name)
			buf.WriteByte('\n')
			for _, table := range schema.Tables {
				buf.WriteString("    ")
				buf.WriteString(table.Name)
				buf.WriteString(" (")
				buf.WriteString(table.Type)
				buf.WriteString(")")
				buf.WriteByte('\n')
				for _, col := range table.Columns {
					buf.WriteString("      ")
					buf.WriteString(col.Name)
					buf.WriteString(": ")
					buf.WriteString(col.Type)
					buf.WriteByte('\n')
				}
			}
		}
	}
	return strings.TrimRight(buf.String(), "\n")
}

// FormatScrapeJSON formats a ClusterInventory as pretty-printed JSON.
func FormatScrapeJSON(inv *action.ClusterInventory) string {
	out, err := json.MarshalIndent(inv, "", "  ")
	if err != nil {
		return fmt.Sprintf("error formatting JSON: %v", err)
	}
	return string(out)
}
