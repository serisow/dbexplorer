// ==============================================================================
// JSON Formatter for DBExplorer
// ==============================================================================
//
// This file implements the Formatter interface for JSON output.
//
// JSON is the DEFAULT output format because:
//   1. Easy for Claude to parse and understand
//   2. Machine-readable for scripting
//   3. Self-describing (includes column names with each row)
//   4. Universal format supported everywhere
//
// Output Characteristics:
//   - Indented with 2 spaces for readability
//   - Consistent field order in responses
//   - NULL values represented as JSON null
//   - Numbers preserved as numbers (not strings)
//
// ==============================================================================
package output

import (
	"encoding/json"

	"github.com/serisow/dbexplorer/internal/database"
	"github.com/serisow/dbexplorer/internal/security"
)

// ==============================================================================
// JSONFormatter Struct
// ==============================================================================

// JSONFormatter implements the Formatter interface for JSON output.
//
// It produces pretty-printed JSON with 2-space indentation.
// All outputs follow a consistent structure with "success" field first.
type JSONFormatter struct{}

// ==============================================================================
// FormatQuery - Format SQL Query Results as JSON
// ==============================================================================

// FormatQuery converts query results to JSON format.
//
// Output structure:
//
//	{
//	  "success": true,
//	  "query": "SELECT * FROM users",
//	  "row_count": 2,
//	  "columns": ["id", "name"],
//	  "rows": [
//	    {"id": 1, "name": "Alice"},
//	    {"id": 2, "name": "Bob"}
//	  ]
//	}
func (f *JSONFormatter) FormatQuery(result *database.QueryResult, query string) string {
	response := QueryResponse{
		Success:  true,
		Query:    query,
		RowCount: result.RowCount,
		Columns:  result.Columns,
		Rows:     result.Rows,
	}

	return toJSON(response)
}

// ==============================================================================
// FormatTables - Format Table List as JSON
// ==============================================================================

// FormatTables converts the table list to JSON format.
//
// Output structure:
//
//	{
//	  "success": true,
//	  "tables": ["users", "posts", "comments"]
//	}
func (f *JSONFormatter) FormatTables(tables []string) string {
	response := TablesResponse{
		Success: true,
		Tables:  tables,
	}

	return toJSON(response)
}

// ==============================================================================
// FormatDescribe - Format Table Description as JSON
// ==============================================================================

// FormatDescribe converts table column info to JSON format.
//
// Output structure:
//
//	{
//	  "success": true,
//	  "table": "users",
//	  "columns": [
//	    {"name": "id", "type": "int", "nullable": false, "key": "PRI"}
//	  ]
//	}
func (f *JSONFormatter) FormatDescribe(table string, columns []database.Column) string {
	response := DescribeResponse{
		Success: true,
		Table:   table,
		Columns: columnsToInfo(columns),
	}

	return toJSON(response)
}

// ==============================================================================
// FormatSchema - Format Full Schema as JSON
// ==============================================================================

// FormatSchema converts the complete database schema to JSON format.
//
// Output structure:
//
//	{
//	  "success": true,
//	  "database": "mydb",
//	  "tables": {
//	    "users": [{"name": "id", "type": "int"}],
//	    "posts": [{"name": "id", "type": "int"}]
//	  }
//	}
func (f *JSONFormatter) FormatSchema(dbName string, schema map[string][]database.Column) string {
	// Convert database.Column slices to ColumnInfo slices
	tables := make(map[string][]ColumnInfo)
	for tableName, columns := range schema {
		tables[tableName] = columnsToInfo(columns)
	}

	response := SchemaResponse{
		Success:  true,
		Database: dbName,
		Tables:   tables,
	}

	return toJSON(response)
}

// ==============================================================================
// FormatError - Format Errors as JSON
// ==============================================================================

// FormatError converts an error to JSON format.
//
// Output structure:
//
//	{
//	  "success": false,
//	  "error": "Error message",
//	  "details": "Technical details"
//	}
//
// For security errors, also includes:
//
//	"blocked_query": "DELETE FROM users"
func (f *JSONFormatter) FormatError(err error, details string) string {
	response := ErrorResponse{
		Success: false,
		Error:   err.Error(),
		Details: details,
	}

	// Check if this is a security error with a blocked query
	if secErr, ok := err.(*security.SecurityError); ok {
		response.BlockedQuery = secErr.BlockedQuery
	}

	return toJSON(response)
}

// ==============================================================================
// Helper Functions
// ==============================================================================

// toJSON converts any value to pretty-printed JSON.
//
// Uses 2-space indentation for readability.
// Returns "{}" if marshaling fails (should never happen with our types).
func toJSON(v interface{}) string {
	// MarshalIndent produces pretty-printed JSON
	// Parameters: value, prefix (empty), indent (2 spaces)
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		// This should never happen with our known types
		// But return valid JSON error just in case
		return `{"success": false, "error": "Internal error: JSON encoding failed"}`
	}
	return string(data)
}
