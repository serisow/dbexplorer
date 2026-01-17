// ==============================================================================
// Package output - Output Formatting for DBExplorer
// ==============================================================================
//
// This package handles formatting query results for display.
//
// Supported formats:
//   - JSON  : Machine-readable, perfect for Claude and scripting (default)
//   - Table : Human-readable ASCII table
//   - CSV   : For data export to spreadsheets
//
// Design Pattern: Strategy Pattern
//   - Formatter interface defines the contract
//   - Different implementations for each format
//   - Easy to add new formats (XML, YAML, etc.)
//
// Response Types:
//   - QueryResponse     : For SQL query results
//   - TablesResponse    : For --tables output
//   - DescribeResponse  : For --describe output
//   - SchemaResponse    : For --schema output
//   - ErrorResponse     : For all error conditions
//
// All responses include a "success" field for easy programmatic checking.
//
// Usage:
//
//	formatter := output.NewFormatter("json")
//	output := formatter.FormatQuery(result, originalQuery)
//	fmt.Println(output)
//
// ==============================================================================
package output

import (
	"github.com/serisow/dbexplorer/internal/database"
)

// ==============================================================================
// Formatter Interface
// ==============================================================================

// Formatter defines the contract for output formatting.
//
// Each format (JSON, Table, CSV) implements this interface.
// The Format* methods take structured data and return formatted strings.
type Formatter interface {
	// FormatQuery formats a query result (SELECT, etc.)
	//
	// Parameters:
	//   - result: The query result with columns and rows
	//   - query: The original SQL query (for reference in output)
	//
	// Returns:
	//   - string: Formatted output ready for printing
	FormatQuery(result *database.QueryResult, query string) string

	// FormatTables formats a list of table names (--tables)
	//
	// Parameters:
	//   - tables: List of table names
	//
	// Returns:
	//   - string: Formatted output
	FormatTables(tables []string) string

	// FormatDescribe formats table column information (--describe)
	//
	// Parameters:
	//   - table: The table name
	//   - columns: List of column definitions
	//
	// Returns:
	//   - string: Formatted output
	FormatDescribe(table string, columns []database.Column) string

	// FormatSchema formats the complete database schema (--schema)
	//
	// Parameters:
	//   - dbName: The database name
	//   - schema: Map of table name -> columns
	//
	// Returns:
	//   - string: Formatted output
	FormatSchema(dbName string, schema map[string][]database.Column) string

	// FormatError formats an error condition
	//
	// Parameters:
	//   - err: The error that occurred
	//   - details: Optional additional details
	//
	// Returns:
	//   - string: Formatted error output
	FormatError(err error, details string) string
}

// ==============================================================================
// Response Types - Structured Data for JSON Output
// ==============================================================================
// These types define the exact structure of JSON output.
// They ensure consistent field names and types across all responses.
// ==============================================================================

// QueryResponse is the JSON structure for SQL query results.
//
// Example output:
//
//	{
//	  "success": true,
//	  "query": "SELECT * FROM users LIMIT 2",
//	  "row_count": 2,
//	  "columns": ["id", "name", "email"],
//	  "rows": [
//	    {"id": 1, "name": "Alice", "email": "alice@example.com"},
//	    {"id": 2, "name": "Bob", "email": "bob@example.com"}
//	  ]
//	}
type QueryResponse struct {
	// Success indicates if the query executed successfully
	Success bool `json:"success"`

	// Query is the original SQL query that was executed
	Query string `json:"query"`

	// RowCount is the number of rows returned
	RowCount int `json:"row_count"`

	// Columns lists the column names in order
	Columns []string `json:"columns"`

	// Rows contains the actual data, each row as a map
	Rows []map[string]interface{} `json:"rows"`
}

// TablesResponse is the JSON structure for --tables output.
//
// Example output:
//
//	{
//	  "success": true,
//	  "tables": ["users", "posts", "comments"]
//	}
type TablesResponse struct {
	// Success indicates if the operation succeeded
	Success bool `json:"success"`

	// Tables is the list of table names
	Tables []string `json:"tables"`
}

// DescribeResponse is the JSON structure for --describe output.
//
// Example output:
//
//	{
//	  "success": true,
//	  "table": "users",
//	  "columns": [
//	    {"name": "id", "type": "int", "nullable": false, "key": "PRI"},
//	    {"name": "email", "type": "varchar(255)", "nullable": false, "key": "UNI"}
//	  ]
//	}
type DescribeResponse struct {
	// Success indicates if the operation succeeded
	Success bool `json:"success"`

	// Table is the name of the described table
	Table string `json:"table"`

	// Columns contains the column definitions
	Columns []ColumnInfo `json:"columns"`
}

// ColumnInfo is the JSON structure for column information.
// Used in DescribeResponse and SchemaResponse.
type ColumnInfo struct {
	// Name is the column name
	Name string `json:"name"`

	// Type is the column's data type
	Type string `json:"type"`

	// Nullable indicates if NULL values are allowed
	Nullable bool `json:"nullable"`

	// Key indicates index type (PRI, UNI, MUL, or empty)
	Key string `json:"key"`
}

// SchemaResponse is the JSON structure for --schema output.
//
// Example output:
//
//	{
//	  "success": true,
//	  "database": "mydb",
//	  "tables": {
//	    "users": [
//	      {"name": "id", "type": "int"},
//	      {"name": "email", "type": "varchar(255)"}
//	    ],
//	    "posts": [...]
//	  }
//	}
type SchemaResponse struct {
	// Success indicates if the operation succeeded
	Success bool `json:"success"`

	// Database is the database name
	Database string `json:"database"`

	// Tables maps table names to their columns
	Tables map[string][]ColumnInfo `json:"tables"`
}

// ErrorResponse is the JSON structure for all error conditions.
//
// Example output:
//
//	{
//	  "success": false,
//	  "error": "CONNECTION_FAILED: Unable to connect",
//	  "details": "dial tcp 127.0.0.1:3306: connection refused"
//	}
type ErrorResponse struct {
	// Success is always false for errors
	Success bool `json:"success"`

	// Error is the main error message
	Error string `json:"error"`

	// Details contains additional technical information (optional)
	Details string `json:"details,omitempty"`

	// BlockedQuery contains the query that was blocked (for security errors)
	BlockedQuery string `json:"blocked_query,omitempty"`
}

// ==============================================================================
// Factory Function
// ==============================================================================

// NewFormatter creates a formatter for the specified output format.
//
// Supported formats:
//   - "json"  : JSON output (default, best for Claude)
//   - "table" : ASCII table output (best for humans)
//   - "csv"   : CSV output (best for export)
//
// Parameters:
//   - format: The desired output format
//
// Returns:
//   - Formatter: The appropriate formatter instance
//
// If an unknown format is specified, defaults to JSON.
func NewFormatter(format string) Formatter {
	switch format {
	case "json":
		return &JSONFormatter{}
	case "table":
		return &TableFormatter{}
	case "csv":
		return &CSVFormatter{}
	default:
		// Default to JSON for unknown formats
		return &JSONFormatter{}
	}
}

// ==============================================================================
// Helper Function - Convert Column to ColumnInfo
// ==============================================================================

// toColumnInfo converts database.Column to output.ColumnInfo.
// This separates the database layer types from output layer types.
func toColumnInfo(col database.Column) ColumnInfo {
	return ColumnInfo{
		Name:     col.Name,
		Type:     col.Type,
		Nullable: col.Nullable,
		Key:      col.Key,
	}
}

// columnsToInfo converts a slice of database.Column to []ColumnInfo.
func columnsToInfo(columns []database.Column) []ColumnInfo {
	result := make([]ColumnInfo, len(columns))
	for i, col := range columns {
		result[i] = toColumnInfo(col)
	}
	return result
}
