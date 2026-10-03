// ==============================================================================
// MySQL Driver Implementation for DBExplorer
// ==============================================================================
//
// This file implements the Driver interface for MySQL/MariaDB databases.
//
// MySQL-Specific Notes:
//   - Uses the go-sql-driver/mysql package
//   - DSN format: user:password@tcp(host:port)/database?timeout=30s
//   - SHOW TABLES to list tables
//   - SHOW COLUMNS FROM table for table description
//
// Connection Handling:
//   - Uses database/sql connection pooling
//   - Ping() to verify connection on Connect()
//   - Proper cleanup in Close()
//
// Type Conversions:
//   - MySQL types are converted to Go types
//   - NULL values become nil in Go
//   - BLOB/TEXT become []byte or string
//   - DATE/DATETIME become time.Time or string
//
// ==============================================================================
package database

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	// MySQL driver - blank import registers the driver with database/sql
	// This allows sql.Open("mysql", dsn) to work
	_ "github.com/go-sql-driver/mysql"

	"github.com/serisow/dbexplorer/internal/config"
	"github.com/serisow/dbexplorer/internal/security"
)

// ==============================================================================
// MySQLDriver Struct
// ==============================================================================

// MySQLDriver implements the Driver interface for MySQL databases.
//
// It wraps a *sql.DB connection and provides MySQL-specific implementations
// of all Driver methods.
type MySQLDriver struct {
	// db is the underlying database connection pool.
	// *sql.DB manages a pool of connections, handling reconnection automatically.
	db *sql.DB

	// databaseName stores the connected database name for later reference.
	// Used in Schema() output and error messages.
	databaseName string
}

// NewMySQLDriver creates a new MySQL driver instance.
//
// Note: This does NOT connect to the database.
// You must call Connect() before using other methods.
//
// Returns:
//   - Driver: A new MySQLDriver instance (implements Driver interface)
//
// Example:
//
//	driver := database.NewMySQLDriver()
//	err := driver.Connect(cfg)
func NewMySQLDriver() Driver {
	return &MySQLDriver{}
}

// ==============================================================================
// Connect - Establish Database Connection
// ==============================================================================

// Connect establishes a connection to the MySQL database.
//
// Steps:
//  1. Build DSN (Data Source Name) from config
//  2. Open connection using database/sql
//  3. Ping to verify connection is alive
//
// The connection is actually a pool - database/sql manages multiple
// connections automatically and reuses them.
//
// Parameters:
//   - cfg: Configuration with host, port, user, password, database
//
// Returns:
//   - error: CONNECTION_FAILED if unable to connect
func (d *MySQLDriver) Connect(cfg *config.Config) error {
	// --------------------------------------------------
	// Step 1: Get DSN from config
	// Format: user:password@tcp(host:port)/database?timeout=30s
	// --------------------------------------------------
	dsn := cfg.DSN()

	// --------------------------------------------------
	// Step 2: Open database connection
	// Note: sql.Open doesn't actually connect - it just validates the DSN
	// The actual connection happens on first query or Ping()
	// --------------------------------------------------
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("CONNECTION_FAILED: Unable to initialize connection: %w", err)
	}

	// --------------------------------------------------
	// Step 3: Verify connection by pinging the database
	// This is where the actual TCP connection happens
	// --------------------------------------------------
	if err := db.Ping(); err != nil {
		// Close the db handle before returning error
		db.Close()
		return fmt.Errorf("CONNECTION_FAILED: Unable to connect to database: %w", err)
	}

	// --------------------------------------------------
	// Step 4: Store the connection and database name
	// --------------------------------------------------
	d.db = db
	d.databaseName = cfg.Database

	return nil
}

// ==============================================================================
// Close - Clean Up Database Connection
// ==============================================================================

// Close cleanly shuts down the database connection pool.
//
// Should be called when done with the driver, typically via defer:
//
//	driver.Connect(cfg)
//	defer driver.Close()
//
// Returns:
//   - error: Any error during close (usually nil)
func (d *MySQLDriver) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// ==============================================================================
// Query - Execute SQL and Return Results
// ==============================================================================

// Query executes a SQL query and returns the results in a structured format.
//
// This method:
//  1. Adds LIMIT clause if not present (safety)
//  2. Executes the query
//  3. Reads column names
//  4. Reads all rows into maps
//
// Parameters:
//   - sqlQuery: The SQL query to execute (must be read-only, pre-validated)
//   - limit: Maximum rows to return (added if no LIMIT in query)
//
// Returns:
//   - *QueryResult: Structured results with columns and rows
//   - error: SQL_ERROR if query execution fails
func (d *MySQLDriver) Query(sqlQuery string, limit int) (*QueryResult, error) {
	// --------------------------------------------------
	// Step 1: Ensure query has a LIMIT clause (safety)
	// If no LIMIT present, add one to prevent huge result sets
	// --------------------------------------------------
	sqlQuery = ensureLimit(sqlQuery, limit)

	// --------------------------------------------------
	// Step 2: Execute the query
	// --------------------------------------------------
	rows, err := d.db.Query(sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("SQL_ERROR: Query execution failed: %w", err)
	}
	defer rows.Close()

	// --------------------------------------------------
	// Step 3: Get column names from result set
	// --------------------------------------------------
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("SQL_ERROR: Unable to read column names: %w", err)
	}

	// --------------------------------------------------
	// Step 4: Read all rows into slice of maps
	// --------------------------------------------------
	resultRows, err := readRows(rows, columns)
	if err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// Step 5: Build and return QueryResult
	// --------------------------------------------------
	return &QueryResult{
		Columns:  columns,
		Rows:     resultRows,
		RowCount: len(resultRows),
	}, nil
}

// ==============================================================================
// Tables - List All Tables in Database
// ==============================================================================

// Tables returns a list of all table names in the current database.
//
// Uses MySQL's SHOW TABLES command to get the list.
// Tables are returned in alphabetical order.
//
// Returns:
//   - []string: List of table names
//   - error: SQL_ERROR if query fails
func (d *MySQLDriver) Tables() ([]string, error) {
	// --------------------------------------------------
	// Execute SHOW TABLES command
	// --------------------------------------------------
	rows, err := d.db.Query("SHOW TABLES")
	if err != nil {
		return nil, fmt.Errorf("SQL_ERROR: Unable to list tables: %w", err)
	}
	defer rows.Close()

	// --------------------------------------------------
	// Read table names from result set
	// SHOW TABLES returns one column with table names
	// --------------------------------------------------
	var tables []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, fmt.Errorf("SQL_ERROR: Unable to read table name: %w", err)
		}
		tables = append(tables, tableName)
	}

	// Check for iteration errors
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SQL_ERROR: Error reading tables: %w", err)
	}

	return tables, nil
}

// ==============================================================================
// Describe - Get Column Information for a Table
// ==============================================================================

// Describe returns detailed information about a table's columns.
//
// Uses MySQL's SHOW COLUMNS FROM table command.
// Returns column name, type, nullable flag, and key type.
//
// Parameters:
//   - table: Name of the table to describe
//
// Returns:
//   - []Column: List of column definitions
//   - error: SQL_ERROR if table doesn't exist
func (d *MySQLDriver) Describe(table string) ([]Column, error) {
	// --------------------------------------------------
	// Execute SHOW COLUMNS FROM table
	// Result columns: Field, Type, Null, Key, Default, Extra
	// --------------------------------------------------
	query := fmt.Sprintf("SHOW COLUMNS FROM `%s`", table)
	rows, err := d.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("SQL_ERROR: Unable to describe table '%s': %w", table, err)
	}
	defer rows.Close()

	// --------------------------------------------------
	// Read column information from result set
	// --------------------------------------------------
	var columns []Column
	for rows.Next() {
		var (
			field      string
			colType    string
			null       string
			key        sql.NullString // Can be NULL
			defaultVal sql.NullString // Can be NULL
			extra      sql.NullString // Can be NULL
		)

		if err := rows.Scan(&field, &colType, &null, &key, &defaultVal, &extra); err != nil {
			return nil, fmt.Errorf("SQL_ERROR: Unable to read column info: %w", err)
		}

		// Convert "YES"/"NO" to boolean
		nullable := (null == "YES")

		// Get key value (handle NULL)
		keyValue := ""
		if key.Valid {
			keyValue = key.String
		}

		columns = append(columns, Column{
			Name:     field,
			Type:     colType,
			Nullable: nullable,
			Key:      keyValue,
		})
	}

	// Check for iteration errors
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SQL_ERROR: Error reading column info: %w", err)
	}

	return columns, nil
}

// ==============================================================================
// Schema - Get Complete Database Schema
// ==============================================================================

// Schema returns the complete database schema: all tables with their columns.
//
// Steps:
//  1. Get list of all tables
//  2. For each table, get column information
//  3. Return as map of table name -> columns
//
// Returns:
//   - map[string][]Column: Complete schema
//   - error: SQL_ERROR if unable to read schema
func (d *MySQLDriver) Schema() (map[string][]Column, error) {
	// --------------------------------------------------
	// Step 1: Get list of all tables
	// --------------------------------------------------
	tables, err := d.Tables()
	if err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// Step 2: For each table, get column information
	// --------------------------------------------------
	schema := make(map[string][]Column)
	for _, table := range tables {
		columns, err := d.Describe(table)
		if err != nil {
			return nil, err
		}
		schema[table] = columns
	}

	return schema, nil
}

// ==============================================================================
// DatabaseName - Get Connected Database Name
// ==============================================================================

// DatabaseName returns the name of the connected database.
//
// Returns:
//   - string: The database name
func (d *MySQLDriver) DatabaseName() string {
	return d.databaseName
}

// ==============================================================================
// Helper Functions
// ==============================================================================

// ensureLimit adds a LIMIT clause to the query if one is not already present.
//
// This is a SAFETY feature to prevent accidentally fetching millions of rows.
// If the query already has a LIMIT, it's left unchanged.
//
// Parameters:
//   - query: The SQL query
//   - limit: Maximum rows to return
//
// Returns:
//   - string: Query with LIMIT clause (possibly added)
//
// Examples:
//
//	ensureLimit("SELECT * FROM users", 1000)
//	// Returns: "SELECT * FROM users LIMIT 1000"
//
//	ensureLimit("SELECT * FROM users LIMIT 10", 1000)
//	// Returns: "SELECT * FROM users LIMIT 10" (unchanged)
//
//	ensureLimit("SHOW TABLES", 1000)
//	// Returns: "SHOW TABLES" (unchanged: SHOW rejects LIMIT)
func ensureLimit(query string, limit int) string {
	// Statements that reject a LIMIT clause are sent as they are:
	// appending one would make the server refuse the whole query
	if !acceptsLimit(query) {
		return strings.TrimSuffix(strings.TrimSpace(query), ";")
	}

	// Check if query already has a LIMIT clause (case-insensitive)
	// We use a simple check - looking for the word "LIMIT" followed by a number
	hasLimit := regexp.MustCompile(`(?i)\bLIMIT\s+\d+`).MatchString(query)

	if !hasLimit {
		// Remove trailing semicolon if present
		query = strings.TrimSuffix(strings.TrimSpace(query), ";")
		// Add LIMIT clause
		query = fmt.Sprintf("%s LIMIT %d", query, limit)
	}

	return query
}

// showWithLimit lists the SHOW statements that accept a LIMIT clause,
// by the word that follows SHOW. Every other SHOW statement rejects it.
var showWithLimit = map[string]bool{
	"WARNINGS": true, // SHOW WARNINGS LIMIT n
	"ERRORS":   true, // SHOW ERRORS LIMIT n
	"PROFILE":  true, // SHOW PROFILE ... LIMIT n
	"BINLOG":   true, // SHOW BINLOG EVENTS ... LIMIT n
	"RELAYLOG": true, // SHOW RELAYLOG EVENTS ... LIMIT n
}

// explainedStatements lists the words that can follow EXPLAIN (or DESCRIBE)
// when it explains a statement: EXPLAIN SELECT ... accepts a LIMIT clause.
// Any other word is a table name: EXPLAIN node is a synonym of DESCRIBE node,
// which rejects LIMIT.
var explainedStatements = map[string]bool{
	"SELECT":     true,
	"WITH":       true,
	"TABLE":      true,
	"INSERT":     true,
	"UPDATE":     true,
	"DELETE":     true,
	"REPLACE":    true,
	"EXTENDED":   true,
	"PARTITIONS": true,
	"ANALYZE":    true,
}

// acceptsLimit reports whether a LIMIT clause can be appended to the query.
//
// Only the statements known to reject LIMIT return false: SHOW (except the
// few listed in showWithLimit), and DESCRIBE, DESC or EXPLAIN of a table.
// Anything else, SELECT first, keeps the LIMIT safety net.
func acceptsLimit(query string) bool {
	words := security.Words(query)
	if len(words) < 2 {
		return true
	}

	switch words[0] {
	case "SHOW":
		return showWithLimit[words[1]]
	case "EXPLAIN", "DESCRIBE", "DESC":
		next := words[1]
		return explainedStatements[next] ||
			strings.HasPrefix(next, "FORMAT") || // EXPLAIN FORMAT=JSON SELECT ...
			strings.HasPrefix(next, "(") // EXPLAIN (SELECT ...)
	}

	return true
}

// readRows converts sql.Rows into a slice of maps.
//
// This function:
//  1. Creates a slice of interface{} to receive values
//  2. Creates a slice of pointers to those interfaces
//  3. Scans each row into the pointers
//  4. Converts values to appropriate Go types
//
// Parameters:
//   - rows: The sql.Rows to read from
//   - columns: Column names for the map keys
//
// Returns:
//   - []map[string]interface{}: Each row as a map
//   - error: Any error during reading
func readRows(rows *sql.Rows, columns []string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	// Create a slice of interface{} to hold each column value
	// And a slice of pointers to those interfaces
	numColumns := len(columns)
	values := make([]interface{}, numColumns)
	valuePtrs := make([]interface{}, numColumns)
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	// Iterate through rows
	for rows.Next() {
		// Scan the row into our value pointers
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("SQL_ERROR: Unable to read row: %w", err)
		}

		// Create a map for this row
		rowMap := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]

			// Convert []byte to string for better JSON output
			// MySQL returns TEXT/VARCHAR as []byte
			if b, ok := val.([]byte); ok {
				rowMap[col] = string(b)
			} else {
				rowMap[col] = val
			}
		}

		result = append(result, rowMap)
	}

	// Check for errors during iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SQL_ERROR: Error during row iteration: %w", err)
	}

	return result, nil
}
