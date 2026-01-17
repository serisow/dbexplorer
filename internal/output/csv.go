// ==============================================================================
// CSV Formatter for DBExplorer
// ==============================================================================
//
// This file implements the Formatter interface for CSV output.
//
// CSV format is designed for DATA EXPORT:
//   - Import into spreadsheets (Excel, Google Sheets)
//   - Data processing pipelines
//   - Archiving query results
//
// Output follows RFC 4180 CSV standard:
//   - Comma-separated values
//   - Fields with commas/quotes are escaped
//   - First row is header with column names
//   - NULL values as empty strings
//
// Example output:
//
//	id,name,email
//	1,Alice,alice@example.com
//	2,Bob,bob@example.com
//
// ==============================================================================
package output

import (
	"bytes"
	"encoding/csv"
	"fmt"

	"github.com/serisow/dbexplorer/internal/database"
)

// ==============================================================================
// CSVFormatter Struct
// ==============================================================================

// CSVFormatter implements the Formatter interface for CSV output.
//
// Uses Go's encoding/csv package which follows RFC 4180.
// Automatically handles escaping of special characters.
type CSVFormatter struct{}

// ==============================================================================
// FormatQuery - Format SQL Query Results as CSV
// ==============================================================================

// FormatQuery converts query results to CSV format.
//
// Output:
//
//	column1,column2,column3
//	value1,value2,value3
//	value4,value5,value6
//
// Note: CSV cannot represent data types, everything becomes a string.
// Use JSON format if type information is important.
func (f *CSVFormatter) FormatQuery(result *database.QueryResult, query string) string {
	// --------------------------------------------------
	// Handle empty results
	// --------------------------------------------------
	if result.RowCount == 0 {
		// Return just the header for empty results
		// This maintains CSV structure even with no data
		return formatCSVHeader(result.Columns)
	}

	// --------------------------------------------------
	// Create a buffer and CSV writer
	// --------------------------------------------------
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// --------------------------------------------------
	// Write header row (column names)
	// --------------------------------------------------
	writer.Write(result.Columns)

	// --------------------------------------------------
	// Write data rows
	// Convert each map to string slice in column order
	// --------------------------------------------------
	for _, row := range result.Rows {
		rowData := make([]string, len(result.Columns))
		for i, col := range result.Columns {
			rowData[i] = formatCSVValue(row[col])
		}
		writer.Write(rowData)
	}

	// --------------------------------------------------
	// Flush the writer to ensure all data is written
	// --------------------------------------------------
	writer.Flush()

	return buf.String()
}

// ==============================================================================
// FormatTables - Format Table List as CSV
// ==============================================================================

// FormatTables converts the table list to CSV format.
//
// Output:
//
//	table
//	users
//	posts
//	comments
func (f *CSVFormatter) FormatTables(tables []string) string {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Header
	writer.Write([]string{"table"})

	// Data rows
	for _, t := range tables {
		writer.Write([]string{t})
	}

	writer.Flush()
	return buf.String()
}

// ==============================================================================
// FormatDescribe - Format Table Description as CSV
// ==============================================================================

// FormatDescribe converts table column info to CSV format.
//
// Output:
//
//	name,type,nullable,key
//	id,int unsigned,false,PRI
//	email,varchar(255),false,UNI
func (f *CSVFormatter) FormatDescribe(tableName string, columns []database.Column) string {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Header
	writer.Write([]string{"name", "type", "nullable", "key"})

	// Data rows
	for _, col := range columns {
		writer.Write([]string{
			col.Name,
			col.Type,
			fmt.Sprintf("%t", col.Nullable),
			col.Key,
		})
	}

	writer.Flush()
	return buf.String()
}

// ==============================================================================
// FormatSchema - Format Full Schema as CSV
// ==============================================================================

// FormatSchema converts the complete database schema to CSV format.
//
// Output:
//
//	table,column,type
//	users,id,int
//	users,email,varchar(255)
//	posts,id,int
//	posts,title,varchar(255)
func (f *CSVFormatter) FormatSchema(dbName string, schema map[string][]database.Column) string {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Header
	writer.Write([]string{"table", "column", "type"})

	// Data rows (one per column across all tables)
	for tableName, columns := range schema {
		for _, col := range columns {
			writer.Write([]string{tableName, col.Name, col.Type})
		}
	}

	writer.Flush()
	return buf.String()
}

// ==============================================================================
// FormatError - Format Errors as CSV (fallback to plain text)
// ==============================================================================

// FormatError converts an error to CSV-compatible format.
//
// Note: Errors don't fit well into CSV format.
// We output a simple 2-column CSV with error information.
//
// Output:
//
//	field,value
//	success,false
//	error,Connection failed
//	details,connection refused
func (f *CSVFormatter) FormatError(err error, details string) string {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Header
	writer.Write([]string{"field", "value"})

	// Error data
	writer.Write([]string{"success", "false"})
	writer.Write([]string{"error", err.Error()})
	if details != "" {
		writer.Write([]string{"details", details})
	}

	writer.Flush()
	return buf.String()
}

// ==============================================================================
// Helper Functions
// ==============================================================================

// formatCSVValue converts any value to a CSV-safe string.
//
// Handles:
//   - nil -> empty string (standard CSV NULL representation)
//   - strings -> as-is (csv.Writer handles escaping)
//   - numbers -> string representation
//   - others -> fmt.Sprintf
func formatCSVValue(v interface{}) string {
	if v == nil {
		// NULL values become empty strings in CSV
		// This is the common convention
		return ""
	}

	// Let fmt.Sprintf handle the conversion
	return fmt.Sprintf("%v", v)
}

// formatCSVHeader creates a header-only CSV when there are no results.
func formatCSVHeader(columns []string) string {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Write(columns)
	writer.Flush()
	return buf.String()
}
