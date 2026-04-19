package action

import (
	"fmt"
)

// ClusterInventory represents the full nested hierarchy of a Trino cluster.
type ClusterInventory struct {
	Catalogs []CatalogEntry
	Warnings []string
}

// CatalogEntry represents a catalog and its schemas.
type CatalogEntry struct {
	Name    string
	Schemas []SchemaEntry
}

// SchemaEntry represents a schema and its tables/views.
type SchemaEntry struct {
	Name   string
	Tables []TableEntry
}

// TableEntry represents a table or view with its columns.
type TableEntry struct {
	Name    string
	Type    string
	Columns []ColumnEntry
}

// ColumnEntry represents a column in a table or view.
type ColumnEntry struct {
	Name string
	Type string
}

// RunScrape traverses the entire Trino cluster hierarchy and returns a complete inventory.
// It runs sequential queries: catalogs → schemas → tables → columns.
// Errors are recorded as warnings and the scrape continues.
func RunScrape(client QueryExecutor) (*ClusterInventory, error) {
	inv := &ClusterInventory{}

	// Step 1: Get all catalogs
	catalogRows, err := client.Execute("SHOW CATALOGS")
	if err != nil {
		return nil, fmt.Errorf("failed to list catalogs: %w", err)
	}

	for _, catRow := range catalogRows {
		catalogName := fmt.Sprintf("%v", catRow["Catalog"])
		catEntry := CatalogEntry{Name: catalogName}

		// Step 2: Get schemas for this catalog
		schemaRows, err := client.Execute(fmt.Sprintf("SHOW SCHEMAS FROM %s", quoteIdent(catalogName)))
		if err != nil {
			inv.Warnings = append(inv.Warnings, fmt.Sprintf("catalog %s: %v", catalogName, err))
			inv.Catalogs = append(inv.Catalogs, catEntry)
			continue
		}

		for _, schemaRow := range schemaRows {
			schemaName := fmt.Sprintf("%v", schemaRow["Schema"])
			schemaEntry := SchemaEntry{Name: schemaName}

			// Step 3: Get tables for this schema
			tableSQL := fmt.Sprintf(
					"SELECT table_name, table_type FROM %s.information_schema.tables WHERE table_schema = %s",
					quoteIdent(catalogName), quoteLit(schemaName),
			)
			tableRows, err := client.Execute(tableSQL)
			if err != nil {
				inv.Warnings = append(inv.Warnings, fmt.Sprintf("schema %s.%s: %v", catalogName, schemaName, err))
				catEntry.Schemas = append(catEntry.Schemas, schemaEntry)
				continue
			}

			for _, tableRow := range tableRows {
				tableName := fmt.Sprintf("%v", tableRow["table_name"])
				tableType := fmt.Sprintf("%v", tableRow["table_type"])
				tableEntry := TableEntry{Name: tableName, Type: tableType}

				// Step 4: Get columns for this table
				colSQL := fmt.Sprintf("SHOW COLUMNS FROM %s.%s.%s", quoteIdent(catalogName), quoteIdent(schemaName), quoteIdent(tableName))
				colRows, err := client.Execute(colSQL)
				if err != nil {
					inv.Warnings = append(inv.Warnings, fmt.Sprintf("table %s.%s.%s: %v", catalogName, schemaName, tableName, err))
					schemaEntry.Tables = append(schemaEntry.Tables, tableEntry)
					continue
				}

				for _, colRow := range colRows {
					colName := fmt.Sprintf("%v", colRow["Column"])
					colType := fmt.Sprintf("%v", colRow["Type"])
					tableEntry.Columns = append(tableEntry.Columns, ColumnEntry{Name: colName, Type: colType})
				}

				schemaEntry.Tables = append(schemaEntry.Tables, tableEntry)
			}

			catEntry.Schemas = append(catEntry.Schemas, schemaEntry)
		}

		inv.Catalogs = append(inv.Catalogs, catEntry)
	}

	return inv, nil
}
