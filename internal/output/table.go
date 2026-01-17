// ==============================================================================
// Table Formatter for DBExplorer
// ==============================================================================
//
// This file implements the Formatter interface for ASCII table output.
//
// Table format is designed for HUMANS reading in a terminal.
// It produces pretty ASCII tables like:
//
//	+----+-------+------------------+
//	| id | name  | email            |
//	+----+-------+------------------+
//	|  1 | Alice | alice@example.com|
//	|  2 | Bob   | bob@example.com  |
//	+----+-------+------------------+
//	2 rows
//
// Uses the tablewriter library for consistent formatting.
//
// ==============================================================================
package output

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/olekukonko/tablewriter"
	"github.com/serisow/dbexplorer/internal/database"
)

// ==============================================================================
// TableFormatter Struct
// ==============================================================================

// TableFormatter implements the Formatter interface for ASCII table output.
//
// Best used when:
//   - A human is reading the output directly
//   - Debugging queries interactively
//   - Quick data inspection
type TableFormatter struct{}

// ==============================================================================
// FormatQuery - Format SQL Query Results as ASCII Table
// ==============================================================================

// FormatQuery converts query results to an ASCII table.
//
// Output:
//
//	+----+-------+
//	| id | name  |
//	+----+-------+
//	|  1 | Alice |
//	|  2 | Bob   |
//	+----+-------+
//	2 rows
func (f *TableFormatter) FormatQuery(result *database.QueryResult, query string) string {
	// --------------------------------------------------
	// Handle empty results
	// --------------------------------------------------
	if result.RowCount == 0 {
		return "No rows returned"
	}

	// --------------------------------------------------
	// Create a buffer to write the table to
	// --------------------------------------------------
	var buf bytes.Buffer

	// --------------------------------------------------
	// Create table writer with our buffer
	// --------------------------------------------------
	table := tablewriter.NewWriter(&buf)

	// Set table style
	table.SetHeader(result.Columns)
	table.SetBorder(true)
	table.SetRowLine(false)

	// --------------------------------------------------
	// Add data rows
	// We need to convert map values to string slice in column order
	// --------------------------------------------------
	for _, row := range result.Rows {
		rowData := make([]string, len(result.Columns))
		for i, col := range result.Columns {
			rowData[i] = formatValue(row[col])
		}
		table.Append(rowData)
	}

	// --------------------------------------------------
	// Render the table
	// --------------------------------------------------
	table.Render()

	// --------------------------------------------------
	// Add row count at the bottom
	// --------------------------------------------------
	buf.WriteString(fmt.Sprintf("%d rows\n", result.RowCount))

	return buf.String()
}

// ==============================================================================
// FormatTables - Format Table List as ASCII Table
// ==============================================================================

// FormatTables converts the table list to an ASCII table.
//
// Output:
//
//	+------------+
//	| TABLE      |
//	+------------+
//	| users      |
//	| posts      |
//	| comments   |
//	+------------+
func (f *TableFormatter) FormatTables(tables []string) string {
	var buf bytes.Buffer

	table := tablewriter.NewWriter(&buf)
	table.SetHeader([]string{"TABLE"})
	table.SetBorder(true)

	for _, t := range tables {
		table.Append([]string{t})
	}

	table.Render()
	buf.WriteString(fmt.Sprintf("%d tables\n", len(tables)))

	return buf.String()
}

// ==============================================================================
// FormatDescribe - Format Table Description as ASCII Table
// ==============================================================================

// FormatDescribe converts table column info to an ASCII table.
//
// Output:
//
//	Table: users
//	+-------+--------------+----------+-----+
//	| NAME  | TYPE         | NULLABLE | KEY |
//	+-------+--------------+----------+-----+
//	| id    | int unsigned | NO       | PRI |
//	| email | varchar(255) | NO       | UNI |
//	+-------+--------------+----------+-----+
func (f *TableFormatter) FormatDescribe(tableName string, columns []database.Column) string {
	var buf bytes.Buffer

	// Table name header
	buf.WriteString(fmt.Sprintf("Table: %s\n", tableName))

	table := tablewriter.NewWriter(&buf)
	table.SetHeader([]string{"NAME", "TYPE", "NULLABLE", "KEY"})
	table.SetBorder(true)

	for _, col := range columns {
		nullable := "NO"
		if col.Nullable {
			nullable = "YES"
		}
		table.Append([]string{col.Name, col.Type, nullable, col.Key})
	}

	table.Render()
	buf.WriteString(fmt.Sprintf("%d columns\n", len(columns)))

	return buf.String()
}

// ==============================================================================
// FormatSchema - Format Full Schema as ASCII Tables
// ==============================================================================

// FormatSchema converts the complete database schema to ASCII tables.
//
// Output: One table per database table, showing columns.
//
//	Database: mydb
//
//	=== users ===
//	+-------+--------------+
//	| NAME  | TYPE         |
//	+-------+--------------+
//	| id    | int          |
//	| email | varchar(255) |
//	+-------+--------------+
//
//	=== posts ===
//	...
func (f *TableFormatter) FormatSchema(dbName string, schema map[string][]database.Column) string {
	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("Database: %s\n\n", dbName))

	// Iterate through tables (note: map order is not guaranteed)
	for tableName, columns := range schema {
		buf.WriteString(fmt.Sprintf("=== %s ===\n", tableName))

		table := tablewriter.NewWriter(&buf)
		table.SetHeader([]string{"NAME", "TYPE"})
		table.SetBorder(true)

		for _, col := range columns {
			table.Append([]string{col.Name, col.Type})
		}

		table.Render()
		buf.WriteString("\n")
	}

	buf.WriteString(fmt.Sprintf("Total: %d tables\n", len(schema)))

	return buf.String()
}

// ==============================================================================
// FormatError - Format Errors as Plain Text
// ==============================================================================

// FormatError converts an error to human-readable text.
//
// Output:
//
//	ERROR: Connection failed
//	Details: dial tcp 127.0.0.1:3306: connection refused
func (f *TableFormatter) FormatError(err error, details string) string {
	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("ERROR: %s\n", err.Error()))

	if details != "" {
		buf.WriteString(fmt.Sprintf("Details: %s\n", details))
	}

	return buf.String()
}

// ==============================================================================
// Helper Functions
// ==============================================================================

// formatValue converts any value to a string for table display.
//
// Handles:
//   - nil -> "NULL"
//   - strings -> as-is (truncated if very long)
//   - numbers -> formatted string
//   - others -> fmt.Sprintf
func formatValue(v interface{}) string {
	if v == nil {
		return "NULL"
	}

	// Convert to string
	str := fmt.Sprintf("%v", v)

	// Truncate very long strings for readability
	// (full data available in JSON format)
	maxLen := 50
	if len(str) > maxLen {
		str = str[:maxLen-3] + "..."
	}

	// Replace newlines with spaces for single-line display
	str = strings.ReplaceAll(str, "\n", " ")

	return str
}
