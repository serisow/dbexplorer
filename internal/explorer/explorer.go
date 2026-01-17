// ==============================================================================
// Package explorer - Main Orchestration Layer for DBExplorer
// ==============================================================================
//
// This package is the HEART of DBExplorer. It orchestrates all the other
// packages to provide a simple, high-level API for database exploration.
//
// Orchestration Flow:
//
//	┌──────────────┐
//	│   Explorer   │  ← You are here (orchestration layer)
//	└──────┬───────┘
//	       │
//	   ┌───┴───┐
//	   ▼       ▼
//	┌──────┐ ┌──────────┐
//	│Config│ │ Security │  ← Validates before anything runs
//	└──────┘ └──────────┘
//	   │
//	   ▼
//	┌──────────┐
//	│ Database │  ← Executes the query
//	└──────────┘
//	   │
//	   ▼
//	┌──────────┐
//	│  Output  │  ← Formats the result
//	└──────────┘
//
// The Explorer provides these operations:
//   - Query()    : Execute a SQL query and return formatted results
//   - Tables()   : List all tables in the database
//   - Describe() : Show column details for a table
//   - Schema()   : Show the complete database schema
//
// Each operation follows the same pattern:
//  1. Validate input (security check for queries)
//  2. Execute database operation
//  3. Format and return result
//
// Usage:
//
//	exp, err := explorer.New(cfg, "json")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer exp.Close()
//
//	output := exp.Query("SELECT * FROM users LIMIT 10")
//	fmt.Println(output)
//
// ==============================================================================
package explorer

import (
	"github.com/serisow/dbexplorer/internal/config"
	"github.com/serisow/dbexplorer/internal/database"
	"github.com/serisow/dbexplorer/internal/output"
	"github.com/serisow/dbexplorer/internal/security"
)

// ==============================================================================
// Explorer Struct - Main Coordinator
// ==============================================================================

// Explorer coordinates database operations with formatting.
//
// It holds references to:
//   - Database driver (for executing queries)
//   - Formatter (for converting results to output format)
//   - Config (for settings like max_results)
//
// The Explorer handles the full lifecycle:
//   - Connect on creation (New)
//   - Execute operations (Query, Tables, etc.)
//   - Clean up on Close
type Explorer struct {
	// driver is the database connection and query executor.
	// Implements database.Driver interface.
	driver database.Driver

	// formatter converts query results to the desired output format.
	// Implements output.Formatter interface.
	formatter output.Formatter

	// config holds settings like max_results for query limiting.
	config *config.Config
}

// ==============================================================================
// Constructor - New Explorer
// ==============================================================================

// New creates a new Explorer with an established database connection.
//
// This function:
//  1. Creates the appropriate database driver
//  2. Connects to the database
//  3. Sets up the output formatter
//
// Parameters:
//   - cfg: Configuration with database connection details
//   - format: Output format ("json", "table", "csv")
//
// Returns:
//   - *Explorer: Ready-to-use explorer instance
//   - error: Connection or driver creation errors
//
// Example:
//
//	cfg, _ := config.Load("mydb.yml")
//	exp, err := explorer.New(cfg, "json")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer exp.Close()
func New(cfg *config.Config, format string) (*Explorer, error) {
	// --------------------------------------------------
	// Step 1: Create the appropriate database driver
	// Factory pattern: driver type comes from config
	// --------------------------------------------------
	driver, err := database.NewDriver(cfg.Driver)
	if err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// Step 2: Connect to the database
	// This validates credentials and network connectivity
	// --------------------------------------------------
	if err := driver.Connect(cfg); err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// Step 3: Create the output formatter
	// Factory pattern: format comes from CLI flag
	// --------------------------------------------------
	formatter := output.NewFormatter(format)

	// --------------------------------------------------
	// Step 4: Return the assembled Explorer
	// --------------------------------------------------
	return &Explorer{
		driver:    driver,
		formatter: formatter,
		config:    cfg,
	}, nil
}

// ==============================================================================
// Close - Clean Up Resources
// ==============================================================================

// Close releases the database connection.
//
// Should always be called when done with the Explorer.
// Best used with defer:
//
//	exp, _ := explorer.New(cfg, "json")
//	defer exp.Close()
func (e *Explorer) Close() error {
	if e.driver != nil {
		return e.driver.Close()
	}
	return nil
}

// ==============================================================================
// Query - Execute SQL and Return Formatted Results
// ==============================================================================

// Query executes a SQL query and returns formatted output.
//
// This is the main operation of DBExplorer. It:
//  1. Validates the query is read-only (SECURITY)
//  2. Executes the query against the database
//  3. Formats the results in the configured format
//
// Parameters:
//   - sql: The SQL query to execute (must be read-only)
//
// Returns:
//   - string: Formatted output (JSON, table, or CSV)
//
// If the query is blocked by security or fails to execute,
// the output will contain a formatted error message.
//
// Example:
//
//	output := exp.Query("SELECT * FROM users LIMIT 10")
//	fmt.Println(output)  // JSON with results
//
//	output := exp.Query("DELETE FROM users")
//	fmt.Println(output)  // JSON with security error
func (e *Explorer) Query(sql string) string {
	// --------------------------------------------------
	// SECURITY CHECK: Validate the query is read-only
	// This MUST happen before any database operation
	// --------------------------------------------------
	if err := security.ValidateQuery(sql); err != nil {
		// Query is not allowed - return formatted error
		return e.formatter.FormatError(err, "")
	}

	// --------------------------------------------------
	// Execute the query
	// MaxResults from config provides safety limiting
	// --------------------------------------------------
	result, err := e.driver.Query(sql, e.config.MaxResults)
	if err != nil {
		return e.formatter.FormatError(err, "")
	}

	// --------------------------------------------------
	// Format and return the results
	// --------------------------------------------------
	return e.formatter.FormatQuery(result, sql)
}

// ==============================================================================
// Tables - List All Tables
// ==============================================================================

// Tables returns a formatted list of all tables in the database.
//
// This operation is always safe (read-only SHOW TABLES).
//
// Returns:
//   - string: Formatted table list
//
// Example:
//
//	output := exp.Tables()
//	fmt.Println(output)
//	// JSON: {"success": true, "tables": ["users", "posts"]}
func (e *Explorer) Tables() string {
	// --------------------------------------------------
	// Get table list from database
	// --------------------------------------------------
	tables, err := e.driver.Tables()
	if err != nil {
		return e.formatter.FormatError(err, "")
	}

	// --------------------------------------------------
	// Format and return
	// --------------------------------------------------
	return e.formatter.FormatTables(tables)
}

// ==============================================================================
// Describe - Show Table Structure
// ==============================================================================

// Describe returns formatted column information for a table.
//
// This operation is always safe (read-only SHOW COLUMNS).
//
// Parameters:
//   - table: Name of the table to describe
//
// Returns:
//   - string: Formatted column information
//
// Example:
//
//	output := exp.Describe("users")
//	fmt.Println(output)
//	// JSON: {"success": true, "table": "users", "columns": [...]}
func (e *Explorer) Describe(table string) string {
	// --------------------------------------------------
	// Get column information from database
	// --------------------------------------------------
	columns, err := e.driver.Describe(table)
	if err != nil {
		return e.formatter.FormatError(err, "")
	}

	// --------------------------------------------------
	// Format and return
	// --------------------------------------------------
	return e.formatter.FormatDescribe(table, columns)
}

// ==============================================================================
// Schema - Show Complete Database Schema
// ==============================================================================

// Schema returns the complete database schema (all tables and columns).
//
// This can be a large operation on databases with many tables.
// Consider using Tables() + Describe() for targeted exploration.
//
// Returns:
//   - string: Formatted complete schema
//
// Example:
//
//	output := exp.Schema()
//	fmt.Println(output)
//	// JSON: {"success": true, "database": "mydb", "tables": {...}}
func (e *Explorer) Schema() string {
	// --------------------------------------------------
	// Get complete schema from database
	// --------------------------------------------------
	schema, err := e.driver.Schema()
	if err != nil {
		return e.formatter.FormatError(err, "")
	}

	// --------------------------------------------------
	// Format and return
	// --------------------------------------------------
	return e.formatter.FormatSchema(e.driver.DatabaseName(), schema)
}

// ==============================================================================
// FormatError - Expose Error Formatting
// ==============================================================================

// FormatError formats an error message using the configured formatter.
//
// This is useful when errors occur before the Explorer is fully set up
// (e.g., during config loading).
//
// Parameters:
//   - err: The error to format
//   - details: Additional details (can be empty)
//
// Returns:
//   - string: Formatted error message
func (e *Explorer) FormatError(err error, details string) string {
	return e.formatter.FormatError(err, details)
}

// ==============================================================================
// Standalone Error Formatter
// ==============================================================================

// FormatErrorStandalone formats an error without an Explorer instance.
//
// Use this when you need to output an error but don't have a connected
// Explorer (e.g., config loading failed before we could connect).
//
// Parameters:
//   - err: The error to format
//   - details: Additional details
//   - format: Output format ("json", "table", "csv")
//
// Returns:
//   - string: Formatted error message
func FormatErrorStandalone(err error, details string, format string) string {
	formatter := output.NewFormatter(format)
	return formatter.FormatError(err, details)
}
