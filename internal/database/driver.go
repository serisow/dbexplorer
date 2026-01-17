// ==============================================================================
// Package database - Database Driver Abstraction Layer
// ==============================================================================
//
// This package provides:
//   1. Driver interface - Abstract contract for database operations
//   2. Data types       - QueryResult, Column structs for query results
//   3. Factory function - NewDriver() to create the right driver instance
//
// Design Pattern: Strategy Pattern + Factory Pattern
//   - Strategy: Different database implementations behind same interface
//   - Factory: Centralized creation of driver instances
//
// Why an Interface?
//   - Today we support MySQL
//   - Tomorrow we can add PostgreSQL, SQLite, etc.
//   - The rest of the application doesn't need to change
//   - Each driver handles its database-specific SQL dialect
//
// Usage:
//
//	driver, err := database.NewDriver("mysql")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	err = driver.Connect(cfg)
//	defer driver.Close()
//
//	result, err := driver.Query("SELECT * FROM users LIMIT 10")
//
// ==============================================================================
package database

import (
	"fmt"

	"github.com/serisow/dbexplorer/internal/config"
)

// ==============================================================================
// Driver Interface - The Contract
// ==============================================================================

// Driver defines the contract that all database implementations must fulfill.
//
// This interface enables:
//   - Swappable database backends (MySQL, PostgreSQL, SQLite)
//   - Testability (can create mock implementations)
//   - Consistent API regardless of underlying database
//
// All methods return errors in a consistent format for the output layer.
type Driver interface {
	// Connect establishes a connection to the database using the provided config.
	// This should validate the connection by pinging the database.
	//
	// Parameters:
	//   - cfg: Configuration containing host, port, user, password, database
	//
	// Returns:
	//   - error: CONNECTION_FAILED error if unable to connect
	//
	// Example:
	//   err := driver.Connect(cfg)
	Connect(cfg *config.Config) error

	// Close cleanly shuts down the database connection.
	// Should be called when done with the driver (typically via defer).
	//
	// Returns:
	//   - error: Any error during disconnection (usually nil)
	//
	// Example:
	//   defer driver.Close()
	Close() error

	// Query executes a SQL query and returns the results.
	// The query should already be validated by the security package.
	//
	// Parameters:
	//   - sql: The SQL query to execute (must be read-only)
	//   - limit: Maximum number of rows to return (safety limit)
	//
	// Returns:
	//   - *QueryResult: Contains columns, rows, and row count
	//   - error: SQL_ERROR if query fails
	//
	// Example:
	//   result, err := driver.Query("SELECT * FROM users", 1000)
	Query(sql string, limit int) (*QueryResult, error)

	// Tables returns a list of all table names in the current database.
	// Used by the --tables flag.
	//
	// Returns:
	//   - []string: List of table names, sorted alphabetically
	//   - error: SQL_ERROR if unable to retrieve table list
	//
	// Example:
	//   tables, err := driver.Tables()
	//   // tables = ["users", "posts", "comments"]
	Tables() ([]string, error)

	// Describe returns detailed information about a table's columns.
	// Used by the --describe=TABLE flag.
	//
	// Parameters:
	//   - table: Name of the table to describe
	//
	// Returns:
	//   - []Column: List of column definitions
	//   - error: SQL_ERROR if table doesn't exist or query fails
	//
	// Example:
	//   columns, err := driver.Describe("users")
	Describe(table string) ([]Column, error)

	// Schema returns the complete database schema (all tables with their columns).
	// Used by the --schema flag.
	//
	// Returns:
	//   - map[string][]Column: Map of table name -> column definitions
	//   - error: SQL_ERROR if unable to retrieve schema
	//
	// Example:
	//   schema, err := driver.Schema()
	//   // schema["users"] = [{Name: "id", Type: "int"}, ...]
	Schema() (map[string][]Column, error)

	// DatabaseName returns the name of the connected database.
	// Useful for schema output and error messages.
	//
	// Returns:
	//   - string: The database name from config
	DatabaseName() string
}

// ==============================================================================
// Data Types - Query Results and Column Definitions
// ==============================================================================

// QueryResult holds the results of a SQL query execution.
//
// This struct is database-agnostic - all drivers convert their native
// results into this common format.
type QueryResult struct {
	// Columns contains the names of the result columns in order.
	// Example: ["id", "name", "email"]
	Columns []string

	// Rows contains the query results as a slice of maps.
	// Each map represents one row: column name -> value
	// Example: [{"id": 1, "name": "Alice"}, {"id": 2, "name": "Bob"}]
	//
	// Values are interface{} because they can be different types:
	//   - int64 for integers
	//   - float64 for decimals
	//   - string for text
	//   - []byte for binary data
	//   - time.Time for dates
	//   - nil for NULL values
	Rows []map[string]interface{}

	// RowCount is the number of rows returned.
	// This is len(Rows), but included for convenience in JSON output.
	RowCount int
}

// Column describes a single column in a database table.
//
// Used by Describe() and Schema() to provide table structure information.
type Column struct {
	// Name is the column name.
	// Example: "user_id", "email", "created_at"
	Name string

	// Type is the column's data type as reported by the database.
	// Example: "int unsigned", "varchar(255)", "datetime"
	Type string

	// Nullable indicates whether the column allows NULL values.
	// true = NULL allowed, false = NOT NULL
	Nullable bool

	// Key indicates if the column is part of an index.
	// Values: "PRI" (primary key), "UNI" (unique), "MUL" (non-unique index), ""
	Key string
}

// ==============================================================================
// Factory Function - Driver Creation
// ==============================================================================

// NewDriver creates a new database driver instance based on the driver name.
//
// This is the Factory Pattern - centralizing object creation.
// Adding a new database type only requires:
//   1. Creating a new file (e.g., postgres.go)
//   2. Adding a case to this switch statement
//
// Supported drivers:
//   - "mysql": MySQL/MariaDB databases
//   - "postgres": PostgreSQL databases (future)
//
// Parameters:
//   - driverName: The type of database ("mysql", "postgres")
//
// Returns:
//   - Driver: A driver instance (not yet connected)
//   - error: If the driver name is not supported
//
// Example:
//
//	driver, err := database.NewDriver("mysql")
//	if err != nil {
//	    log.Fatal("Unsupported database:", err)
//	}
func NewDriver(driverName string) (Driver, error) {
	switch driverName {
	case "mysql":
		// MySQL driver - the primary supported database
		return NewMySQLDriver(), nil

	case "postgres":
		// PostgreSQL driver - placeholder for future implementation
		// TODO: Implement PostgresDriver in postgres.go
		return nil, fmt.Errorf("DRIVER_ERROR: PostgreSQL driver not yet implemented")

	default:
		// Unknown driver
		return nil, fmt.Errorf("DRIVER_ERROR: Unsupported driver '%s'. Supported: mysql, postgres", driverName)
	}
}
