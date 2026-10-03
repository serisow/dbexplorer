// ==============================================================================
// Package security - SQL Query Validation for DBExplorer
// ==============================================================================
//
// This package is the CRITICAL SAFETY LAYER of DBExplorer.
// It ensures that ONLY read operations are allowed to execute.
//
// Philosophy: "Defense in Depth"
//   - Even if the database user has write permissions, this tool won't execute writes.
//   - We validate queries BEFORE they reach the database.
//   - This is a WHITELIST approach: only explicitly allowed commands pass through.
//
// ALLOWED Operations (Whitelist):
//   - SELECT   : Read data from tables
//   - SHOW     : Display database metadata (tables, columns, status)
//   - DESCRIBE : Display table structure (alias for SHOW COLUMNS)
//   - EXPLAIN  : Show query execution plan
//
// BLOCKED Operations (Everything else, but especially):
//   - INSERT, UPDATE, DELETE  : Data modification
//   - DROP, ALTER, TRUNCATE   : Schema modification
//   - CREATE                  : Object creation
//   - GRANT, REVOKE           : Permission changes
//
// Usage:
//
//	err := security.ValidateQuery("SELECT * FROM users")
//	if err != nil {
//	    // Query is not allowed - DO NOT EXECUTE
//	    log.Fatal(err)
//	}
//	// Safe to execute the query
//
// ==============================================================================
package security

import (
	"fmt"
	"regexp"
	"strings"
)

// ==============================================================================
// Allowed Commands - WHITELIST
// ==============================================================================

// allowedCommands is the WHITELIST of SQL commands that are permitted.
// This is a map for O(1) lookup performance.
//
// IMPORTANT: This is a WHITELIST, not a BLACKLIST.
// Only commands explicitly listed here are allowed.
// Everything else is blocked by default.
var allowedCommands = map[string]bool{
	// SELECT: The primary read command. Retrieves data from tables.
	// Example: SELECT * FROM users WHERE id = 1
	"SELECT": true,

	// SHOW: Displays metadata about the database, tables, columns, etc.
	// Examples:
	//   - SHOW TABLES
	//   - SHOW COLUMNS FROM users
	//   - SHOW DATABASES
	//   - SHOW CREATE TABLE users
	"SHOW": true,

	// DESCRIBE: Shows table structure (columns, types, keys).
	// This is actually an alias for SHOW COLUMNS FROM table.
	// Example: DESCRIBE users
	"DESCRIBE": true,

	// DESC: Short form of DESCRIBE (MySQL supports both)
	// Example: DESC users
	"DESC": true,

	// EXPLAIN: Shows the query execution plan.
	// Useful for understanding how the database will execute a query.
	// Example: EXPLAIN SELECT * FROM users WHERE email LIKE '%@example.com'
	"EXPLAIN": true,
}

// blockedCommands is a list of DANGEROUS commands we explicitly call out in error messages.
// This is for user education - showing them what they tried to do.
// Note: Even commands NOT in this list are blocked (whitelist approach).
var blockedCommands = []string{
	"INSERT",   // Add new rows
	"UPDATE",   // Modify existing rows
	"DELETE",   // Remove rows
	"DROP",     // Delete tables/databases
	"ALTER",    // Modify table structure
	"TRUNCATE", // Delete all rows (fast)
	"CREATE",   // Create new objects
	"GRANT",    // Give permissions
	"REVOKE",   // Remove permissions
	"REPLACE",  // MySQL-specific insert-or-update
	"LOAD",     // Load data from file
	"CALL",     // Execute stored procedures
	"SET",      // Set variables (can be dangerous)
	"LOCK",     // Lock tables
	"UNLOCK",   // Unlock tables
}

// ==============================================================================
// ValidateQuery - Main Validation Function
// ==============================================================================

// ValidateQuery checks if a SQL query is safe to execute.
//
// The function performs these checks:
//  1. Extracts the first SQL command from the query
//  2. Checks if it's in the allowed whitelist
//  3. Returns an error if the command is not allowed
//
// Parameters:
//   - query: The SQL query string to validate
//
// Returns:
//   - error: nil if query is safe, error with details if blocked
//
// Example:
//
//	err := ValidateQuery("SELECT * FROM users")  // nil (allowed)
//	err := ValidateQuery("DELETE FROM users")   // error (blocked)
func ValidateQuery(query string) error {
	// --------------------------------------------------
	// Step 1: Extract the first command from the query
	// --------------------------------------------------
	command := extractFirstCommand(query)

	// --------------------------------------------------
	// Step 2: Check if command is empty (invalid query)
	// --------------------------------------------------
	if command == "" {
		return fmt.Errorf("SECURITY: Empty or invalid query")
	}

	// --------------------------------------------------
	// Step 3: Check against the WHITELIST
	// --------------------------------------------------
	if !allowedCommands[command] {
		return &SecurityError{
			Message:      "SECURITY: Only read operations allowed (SELECT, SHOW, DESCRIBE, EXPLAIN)",
			BlockedQuery: query,
			Command:      command,
		}
	}

	// --------------------------------------------------
	// Query passed validation - safe to execute
	// --------------------------------------------------
	return nil
}

// ==============================================================================
// SecurityError - Custom Error Type for Blocked Queries
// ==============================================================================

// SecurityError provides detailed information about why a query was blocked.
// This allows the output layer to format user-friendly error messages.
type SecurityError struct {
	// Message is the human-readable error message
	Message string

	// BlockedQuery is the original query that was blocked
	BlockedQuery string

	// Command is the SQL command that was detected (e.g., "DELETE")
	Command string
}

// Error implements the error interface.
// This makes SecurityError usable anywhere an error is expected.
func (e *SecurityError) Error() string {
	return e.Message
}

// ==============================================================================
// Helper Functions
// ==============================================================================

// extractFirstCommand parses the SQL query and returns the first SQL keyword.
//
// This function handles:
//   - Leading/trailing whitespace
//   - Case insensitivity (converts to uppercase)
//   - Comments (both -- and /* */ styles)
//   - Multiple statements (only checks the first one)
//
// Examples:
//
//	"SELECT * FROM users"           -> "SELECT"
//	"  select * from users"         -> "SELECT"
//	"/* comment */ SELECT * FROM t" -> "SELECT"
//	"-- comment\nSELECT * FROM t"   -> "SELECT"
func extractFirstCommand(query string) string {
	// --------------------------------------------------
	// Step 1: Normalize the query
	// - Trim whitespace
	// - Convert to uppercase for case-insensitive comparison
	// --------------------------------------------------
	normalized := strings.TrimSpace(query)
	normalized = strings.ToUpper(normalized)

	// --------------------------------------------------
	// Step 2: Remove SQL comments
	// MySQL supports two comment styles:
	//   -- single line comment
	//   /* multi-line comment */
	// --------------------------------------------------
	normalized = removeComments(normalized)

	// --------------------------------------------------
	// Step 3: Extract the first word (SQL command)
	// The first word before any whitespace or special char
	// --------------------------------------------------
	// Split on whitespace and get first token
	fields := strings.Fields(normalized)
	if len(fields) == 0 {
		return ""
	}

	// The first field is the command
	command := fields[0]

	// Remove any trailing special characters (like parentheses)
	// Example: "SELECT(" -> "SELECT"
	re := regexp.MustCompile(`^([A-Z]+)`)
	matches := re.FindStringSubmatch(command)
	if len(matches) > 1 {
		return matches[1]
	}

	return command
}

// Words returns the words of a query, uppercased, with comments removed.
//
// The database layer uses it to recognize the kind of statement, for
// instance to know whether a LIMIT clause can be appended.
//
// Example:
//
//	Words("/* c */ show tables") -> ["SHOW", "TABLES"]
func Words(query string) []string {
	normalized := strings.ToUpper(strings.TrimSpace(query))
	return strings.Fields(removeComments(normalized))
}

// removeComments strips SQL comments from a query string.
//
// Handles:
//   - Single-line comments: -- comment until end of line
//   - Multi-line comments: /* comment spanning multiple lines */
//
// This is important because an attacker might try to hide malicious
// commands inside comments or use comments to confuse the parser.
//
// Example:
//
//	"/* comment */ SELECT * FROM t" -> " SELECT * FROM t"
func removeComments(query string) string {
	// --------------------------------------------------
	// Remove multi-line comments: /* ... */
	// (?s) enables dot to match newlines
	// --------------------------------------------------
	multiLinePattern := regexp.MustCompile(`/\*.*?\*/`)
	query = multiLinePattern.ReplaceAllString(query, " ")

	// --------------------------------------------------
	// Remove single-line comments: -- ... (to end of line)
	// --------------------------------------------------
	singleLinePattern := regexp.MustCompile(`--.*$`)
	// Process line by line to handle -- correctly
	lines := strings.Split(query, "\n")
	for i, line := range lines {
		lines[i] = singleLinePattern.ReplaceAllString(line, "")
	}
	query = strings.Join(lines, " ")

	return query
}

// ==============================================================================
// IsAllowedCommand - Public Helper for Testing
// ==============================================================================

// IsAllowedCommand checks if a SQL command keyword is in the allowed list.
// This is useful for testing and for building help messages.
//
// Parameters:
//   - command: The SQL command to check (case-insensitive)
//
// Returns:
//   - bool: true if allowed, false if blocked
//
// Example:
//
//	IsAllowedCommand("SELECT")  // true
//	IsAllowedCommand("DELETE")  // false
func IsAllowedCommand(command string) bool {
	return allowedCommands[strings.ToUpper(command)]
}

// GetAllowedCommands returns a list of all allowed SQL commands.
// Useful for help messages and documentation.
func GetAllowedCommands() []string {
	commands := make([]string, 0, len(allowedCommands))
	for cmd := range allowedCommands {
		commands = append(commands, cmd)
	}
	return commands
}

// GetBlockedCommands returns a list of commonly blocked SQL commands.
// Useful for error messages to educate users.
func GetBlockedCommands() []string {
	// Return a copy to prevent modification
	result := make([]string, len(blockedCommands))
	copy(result, blockedCommands)
	return result
}
