// ==============================================================================
// DBExplorer - Main Entry Point
// ==============================================================================
//
// This is the CLI entry point for DBExplorer, a READ-ONLY database exploration
// tool designed for safe database inspection.
//
// Philosophy: SIMPLE · SAFE · UNIVERSAL
//
// Usage Examples:
//
//	# Execute a SQL query
//	dbexplorer --config=mydb.yml --sql="SELECT * FROM users LIMIT 10"
//
//	# List all tables
//	dbexplorer --config=mydb.yml --tables
//
//	# Describe a table
//	dbexplorer --config=mydb.yml --describe=users
//
//	# Show complete schema
//	dbexplorer --config=mydb.yml --schema
//
//	# Use DSN instead of config file
//	dbexplorer --dsn="user:pass@tcp(localhost:3306)/mydb" --sql="SELECT 1"
//
//	# Different output formats
//	dbexplorer -c mydb.yml -q "SELECT * FROM users" -f table
//	dbexplorer -c mydb.yml -q "SELECT * FROM users" -f csv
//
// ==============================================================================
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/serisow/dbexplorer/internal/config"
	"github.com/serisow/dbexplorer/internal/explorer"
)

// ==============================================================================
// Version Information
// ==============================================================================

// Version is set at build time via -ldflags
// Example: go build -ldflags "-X main.Version=1.0.0"
var Version = "dev"

// ==============================================================================
// CLI Flags
// ==============================================================================

// flags holds all command-line flag values.
// Grouped here for clarity and easy reference.
type flags struct {
	// Connection flags
	configPath string // Path to YAML config file
	dsn        string // Direct DSN connection string

	// Operation flags (mutually exclusive)
	sqlQuery  string // SQL query to execute
	tables    bool   // List all tables
	describe  string // Table name to describe
	schema    bool   // Show full schema
	showHelp  bool   // Show help message
	version   bool   // Show version

	// Output flags
	format  string // Output format: json, table, csv
	limit   int    // Result limit (safety)
	timeout int    // Query timeout in seconds
	verbose bool   // Verbose output
}

// ==============================================================================
// Main Function
// ==============================================================================

func main() {
	// --------------------------------------------------
	// Parse command-line flags
	// --------------------------------------------------
	f := parseFlags()

	// --------------------------------------------------
	// Handle special flags (help, version)
	// --------------------------------------------------
	if f.showHelp {
		printHelp()
		os.Exit(0)
	}

	if f.version {
		fmt.Printf("dbexplorer version %s\n", Version)
		os.Exit(0)
	}

	// --------------------------------------------------
	// Validate flags: need either config or dsn
	// --------------------------------------------------
	if f.configPath == "" && f.dsn == "" {
		// Try default config path
		f.configPath = config.DefaultConfigPath
	}

	// --------------------------------------------------
	// Validate flags: need an operation
	// --------------------------------------------------
	if f.sqlQuery == "" && !f.tables && f.describe == "" && !f.schema {
		fmt.Println(explorer.FormatErrorStandalone(
			fmt.Errorf("USAGE_ERROR: No operation specified"),
			"Use --sql, --tables, --describe, or --schema",
			f.format,
		))
		os.Exit(1)
	}

	// --------------------------------------------------
	// Load configuration
	// Priority: DSN > Config file
	// --------------------------------------------------
	cfg, err := loadConfig(f)
	if err != nil {
		fmt.Println(explorer.FormatErrorStandalone(err, "", f.format))
		os.Exit(1)
	}

	// --------------------------------------------------
	// Override config with CLI flags
	// --------------------------------------------------
	applyFlagOverrides(cfg, f)

	// --------------------------------------------------
	// Create Explorer (connects to database)
	// --------------------------------------------------
	exp, err := explorer.New(cfg, f.format)
	if err != nil {
		fmt.Println(explorer.FormatErrorStandalone(err, "", f.format))
		os.Exit(1)
	}
	defer exp.Close()

	// --------------------------------------------------
	// Execute the requested operation
	// --------------------------------------------------
	output := executeOperation(exp, f)
	fmt.Println(output)
}

// ==============================================================================
// Flag Parsing
// ==============================================================================

// parseFlags defines and parses all command-line flags.
//
// Returns a flags struct with all parsed values.
func parseFlags() *flags {
	f := &flags{}

	// --------------------------------------------------
	// Connection flags
	// --------------------------------------------------
	flag.StringVar(&f.configPath, "config", "", "Path to YAML config file")
	flag.StringVar(&f.configPath, "c", "", "Path to YAML config file (shorthand)")

	flag.StringVar(&f.dsn, "dsn", "", "Direct DSN connection string")
	flag.StringVar(&f.dsn, "d", "", "Direct DSN connection string (shorthand)")

	// --------------------------------------------------
	// Operation flags
	// --------------------------------------------------
	flag.StringVar(&f.sqlQuery, "sql", "", "SQL query to execute")
	flag.StringVar(&f.sqlQuery, "q", "", "SQL query to execute (shorthand)")

	flag.BoolVar(&f.tables, "tables", false, "List all tables")
	flag.BoolVar(&f.tables, "t", false, "List all tables (shorthand)")

	flag.StringVar(&f.describe, "describe", "", "Table name to describe")

	flag.BoolVar(&f.schema, "schema", false, "Show complete database schema")
	flag.BoolVar(&f.schema, "s", false, "Show complete database schema (shorthand)")

	// --------------------------------------------------
	// Output flags
	// --------------------------------------------------
	flag.StringVar(&f.format, "format", "json", "Output format: json, table, csv")
	flag.StringVar(&f.format, "f", "json", "Output format (shorthand)")

	flag.IntVar(&f.limit, "limit", 0, "Maximum number of results (0 = use config default)")
	flag.IntVar(&f.limit, "l", 0, "Maximum number of results (shorthand)")

	flag.IntVar(&f.timeout, "timeout", 0, "Query timeout in seconds (0 = use config default)")

	flag.BoolVar(&f.verbose, "verbose", false, "Enable verbose output")
	flag.BoolVar(&f.verbose, "v", false, "Enable verbose output (shorthand)")

	// --------------------------------------------------
	// Help and version flags
	// --------------------------------------------------
	flag.BoolVar(&f.showHelp, "help", false, "Show help message")
	flag.BoolVar(&f.showHelp, "h", false, "Show help message (shorthand)")

	flag.BoolVar(&f.version, "version", false, "Show version")

	// --------------------------------------------------
	// Parse the flags
	// --------------------------------------------------
	flag.Parse()

	return f
}

// ==============================================================================
// Configuration Loading
// ==============================================================================

// loadConfig loads configuration from either DSN or config file.
//
// Priority:
//  1. DSN (--dsn) - direct connection string
//  2. Config file (--config) - YAML file
//  3. Default config (~/.dbexplorer/default.yml)
func loadConfig(f *flags) (*config.Config, error) {
	// --------------------------------------------------
	// Option 1: Use DSN if provided
	// --------------------------------------------------
	if f.dsn != "" {
		return config.FromDSN(f.dsn)
	}

	// --------------------------------------------------
	// Option 2: Load from config file
	// --------------------------------------------------
	return config.Load(f.configPath)
}

// applyFlagOverrides applies CLI flag values to the config.
//
// CLI flags take precedence over config file values.
func applyFlagOverrides(cfg *config.Config, f *flags) {
	// Override limit if specified on command line
	if f.limit > 0 {
		cfg.MaxResults = f.limit
	}

	// Override timeout if specified on command line
	if f.timeout > 0 {
		cfg.Timeout = f.timeout
	}
}

// ==============================================================================
// Operation Execution
// ==============================================================================

// executeOperation runs the requested operation and returns the output.
//
// Only one operation should be specified (enforced by flag usage).
// Priority order if multiple specified: sql > tables > describe > schema
func executeOperation(exp *explorer.Explorer, f *flags) string {
	// --------------------------------------------------
	// Priority 1: SQL Query
	// --------------------------------------------------
	if f.sqlQuery != "" {
		return exp.Query(f.sqlQuery)
	}

	// --------------------------------------------------
	// Priority 2: List Tables
	// --------------------------------------------------
	if f.tables {
		return exp.Tables()
	}

	// --------------------------------------------------
	// Priority 3: Describe Table
	// --------------------------------------------------
	if f.describe != "" {
		return exp.Describe(f.describe)
	}

	// --------------------------------------------------
	// Priority 4: Full Schema
	// --------------------------------------------------
	if f.schema {
		return exp.Schema()
	}

	// --------------------------------------------------
	// This shouldn't happen (validated earlier)
	// --------------------------------------------------
	return exp.FormatError(
		fmt.Errorf("INTERNAL_ERROR: No operation to execute"),
		"",
	)
}

// ==============================================================================
// Help Message
// ==============================================================================

// printHelp displays the help message with usage examples.
func printHelp() {
	help := `
DBExplorer - A READ-ONLY database exploration tool
Version: ` + Version + `

PHILOSOPHY: SIMPLE · SAFE · UNIVERSAL

USAGE:
  dbexplorer [flags]

CONNECTION FLAGS:
  -c, --config <file>    Path to YAML config file (default: ~/.dbexplorer/default.yml)
  -d, --dsn <string>     Direct DSN: user:pass@tcp(host:port)/database

OPERATION FLAGS (choose one):
  -q, --sql <query>      Execute a SQL query (SELECT, SHOW, DESCRIBE, EXPLAIN only)
  -t, --tables           List all tables in the database
      --describe <table> Show columns and types for a table
  -s, --schema           Show complete database schema

OUTPUT FLAGS:
  -f, --format <format>  Output format: json (default), table, csv
  -l, --limit <n>        Maximum rows for SELECT queries (default: 1000)
      --timeout <n>      Query timeout in seconds (default: 30)
  -v, --verbose          Enable verbose output

OTHER FLAGS:
  -h, --help             Show this help message
      --version          Show version information

EXAMPLES:
  # Execute a query using a config file
  dbexplorer -c mydb.yml -q "SELECT * FROM users LIMIT 10"

  # List tables with table format output
  dbexplorer -c mydb.yml -t -f table

  # Describe a table
  dbexplorer -c mydb.yml --describe=users

  # Use DSN directly
  dbexplorer -d "root:pass@tcp(localhost:3306)/mydb" -q "SELECT 1"

  # Export to CSV
  dbexplorer -c mydb.yml -q "SELECT * FROM users" -f csv > users.csv

SECURITY:
  ✓ READ-ONLY: Only SELECT, SHOW, DESCRIBE, EXPLAIN are allowed
  ✓ All other SQL commands (INSERT, UPDATE, DELETE, etc.) are BLOCKED
  ✓ SELECT results limited to 1000 rows by default (safety)

CONFIG FILE FORMAT (YAML):
  driver: mysql
  host: localhost
  port: 3306
  user: readonly_user
  password: ${DB_PASSWORD}  # Supports environment variables
  database: mydb
  timeout: 30
  max_results: 1000

For more information: https://github.com/serisow/dbexplorer
`
	fmt.Println(help)
}
