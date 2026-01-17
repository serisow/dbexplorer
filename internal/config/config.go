// ==============================================================================
// Package config - Configuration Management for DBExplorer
// ==============================================================================
//
// This package handles:
//   1. Loading configuration from YAML files
//   2. Expanding environment variables in config values (e.g., ${DB_PASSWORD})
//   3. Providing sensible defaults for optional settings
//   4. Building DSN (Data Source Name) strings for database connections
//
// Config File Format (YAML):
//
//	driver: mysql           # mysql | postgres (future)
//	host: localhost
//	port: 3306
//	user: readonly_user
//	password: ${DB_PASSWORD}  # Supports environment variables
//	database: mydb
//	timeout: 30               # Optional: connection timeout in seconds
//	max_results: 1000         # Optional: safety limit for query results
//
// Usage:
//
//	cfg, err := config.Load("path/to/config.yml")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	dsn := cfg.DSN()  // Returns: "user:pass@tcp(host:port)/database"
//
// ==============================================================================
package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// ==============================================================================
// Constants - Default Values
// ==============================================================================

const (
	// DefaultTimeout is the default database connection/query timeout in seconds.
	// 30 seconds is a reasonable default for most queries.
	DefaultTimeout = 30

	// DefaultMaxResults is the safety limit for query results.
	// Prevents accidentally fetching millions of rows.
	DefaultMaxResults = 1000

	// DefaultPort is the default MySQL port.
	DefaultPort = 3306

	// DefaultHost is the default database host.
	DefaultHost = "localhost"

	// DefaultDriver is the default database driver.
	DefaultDriver = "mysql"

	// DefaultConfigPath is where we look for config if none specified.
	// Following XDG-like conventions for user config.
	DefaultConfigPath = "~/.dbexplorer/default.yml"
)

// ==============================================================================
// Config Struct - Main Configuration Container
// ==============================================================================

// Config holds all database connection and behavior settings.
// Fields are populated from YAML config file or DSN string.
type Config struct {
	// Driver specifies which database to connect to.
	// Supported: "mysql" (now), "postgres" (future)
	Driver string `yaml:"driver"`

	// Host is the database server hostname or IP address.
	Host string `yaml:"host"`

	// Port is the database server port number.
	Port int `yaml:"port"`

	// User is the database username for authentication.
	User string `yaml:"user"`

	// Password is the database password for authentication.
	// Can contain environment variable references like ${DB_PASSWORD}
	Password string `yaml:"password"`

	// Database is the name of the database to connect to.
	Database string `yaml:"database"`

	// Timeout is the connection/query timeout in seconds.
	// Default: 30 seconds
	Timeout int `yaml:"timeout"`

	// MaxResults is the maximum number of rows to return from queries.
	// This is a safety limit to prevent accidentally fetching huge result sets.
	// Default: 1000
	MaxResults int `yaml:"max_results"`
}

// ==============================================================================
// Load - Main Entry Point for Loading Configuration
// ==============================================================================

// Load reads a YAML configuration file and returns a populated Config struct.
//
// The function performs these steps:
//  1. Read the file from disk
//  2. Expand environment variables in the content (e.g., ${DB_PASSWORD} -> actual value)
//  3. Parse the YAML into a Config struct
//  4. Apply default values for any missing optional fields
//
// Parameters:
//   - path: Path to the YAML config file
//
// Returns:
//   - *Config: Populated configuration struct
//   - error: Any error during file reading, parsing, or validation
//
// Example:
//
//	cfg, err := config.Load("/path/to/config.yml")
func Load(path string) (*Config, error) {
	// --------------------------------------------------
	// Step 1: Expand ~ to home directory if present
	// --------------------------------------------------
	expandedPath := expandHomePath(path)

	// --------------------------------------------------
	// Step 2: Read the config file from disk
	// --------------------------------------------------
	data, err := os.ReadFile(expandedPath)
	if err != nil {
		return nil, fmt.Errorf("CONFIG_ERROR: Cannot read config file: %w", err)
	}

	// --------------------------------------------------
	// Step 3: Expand environment variables in the content
	// This allows secrets like passwords to come from env vars
	// Example: ${DB_PASSWORD} becomes the actual password value
	// --------------------------------------------------
	expandedData := expandEnvVars(string(data))

	// --------------------------------------------------
	// Step 4: Parse YAML into Config struct
	// --------------------------------------------------
	var cfg Config
	if err := yaml.Unmarshal([]byte(expandedData), &cfg); err != nil {
		return nil, fmt.Errorf("CONFIG_ERROR: Invalid YAML format: %w", err)
	}

	// --------------------------------------------------
	// Step 5: Apply defaults for any missing optional fields
	// --------------------------------------------------
	applyDefaults(&cfg)

	// --------------------------------------------------
	// Step 6: Validate required fields
	// --------------------------------------------------
	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// ==============================================================================
// DSN - Build Database Connection String
// ==============================================================================

// DSN returns a Data Source Name string for connecting to the database.
// The format depends on the driver:
//
// MySQL format:
//
//	user:password@tcp(host:port)/database?timeout=30s
//
// This string is passed directly to sql.Open() to establish a connection.
//
// Example:
//
//	cfg.DSN() // Returns: "readonly:secret@tcp(localhost:3306)/mydb?timeout=30s"
func (c *Config) DSN() string {
	switch c.Driver {
	case "mysql":
		// MySQL DSN format: user:password@tcp(host:port)/database?params
		// The timeout parameter ensures we don't hang forever on connection
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?timeout=%ds",
			c.User,
			c.Password,
			c.Host,
			c.Port,
			c.Database,
			c.Timeout,
		)
	case "postgres":
		// PostgreSQL DSN format (for future implementation)
		// Format: postgres://user:password@host:port/database?sslmode=disable
		return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable&connect_timeout=%d",
			c.User,
			c.Password,
			c.Host,
			c.Port,
			c.Database,
			c.Timeout,
		)
	default:
		// Fallback to MySQL format for unknown drivers
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?timeout=%ds",
			c.User,
			c.Password,
			c.Host,
			c.Port,
			c.Database,
			c.Timeout,
		)
	}
}

// ==============================================================================
// FromDSN - Parse a DSN String into Config
// ==============================================================================

// FromDSN creates a Config from a DSN (Data Source Name) string.
// This allows users to pass connection details directly on the command line
// instead of using a config file.
//
// Supported DSN format (MySQL):
//
//	user:password@tcp(host:port)/database
//
// Parameters:
//   - dsn: The DSN string to parse
//
// Returns:
//   - *Config: Populated configuration struct
//   - error: Any parsing error
//
// Example:
//
//	cfg, err := config.FromDSN("root:secret@tcp(localhost:3306)/mydb")
func FromDSN(dsn string) (*Config, error) {
	// --------------------------------------------------
	// Parse MySQL DSN format: user:pass@tcp(host:port)/database
	// --------------------------------------------------
	// Regex breakdown:
	//   ^([^:]+)          - Username (everything before first :)
	//   :([^@]*)          - Password (everything between : and @)
	//   @tcp\(            - Literal "@tcp("
	//   ([^:]+)           - Host (everything before : inside parens)
	//   :(\d+)            - Port (digits after :)
	//   \)/               - Literal ")/"
	//   (.+)$             - Database name (everything after /)
	// --------------------------------------------------
	pattern := `^([^:]+):([^@]*)@tcp\(([^:]+):(\d+)\)/(.+)$`
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(dsn)

	if matches == nil {
		return nil, fmt.Errorf("CONFIG_ERROR: Invalid DSN format. Expected: user:pass@tcp(host:port)/database")
	}

	// Parse port from string to int
	var port int
	fmt.Sscanf(matches[4], "%d", &port)

	cfg := &Config{
		Driver:   "mysql", // DSN format implies MySQL
		User:     matches[1],
		Password: matches[2],
		Host:     matches[3],
		Port:     port,
		Database: matches[5],
	}

	// Apply defaults for optional fields
	applyDefaults(cfg)

	return cfg, nil
}

// ==============================================================================
// Helper Functions
// ==============================================================================

// expandEnvVars replaces ${VAR_NAME} patterns with actual environment variable values.
//
// This allows sensitive data like passwords to be stored in environment variables
// instead of being hardcoded in config files.
//
// Example:
//
//	input:  "password: ${DB_PASSWORD}"
//	output: "password: actual_secret_value"
//
// If an environment variable is not set, it will be replaced with an empty string.
func expandEnvVars(content string) string {
	// --------------------------------------------------
	// Regex pattern to match ${VAR_NAME}
	// \$\{      - Literal "${" (escaped)
	// ([^}]+)   - Capture group: one or more non-} characters (the var name)
	// \}        - Literal "}"
	// --------------------------------------------------
	re := regexp.MustCompile(`\$\{([^}]+)\}`)

	// Replace each ${VAR_NAME} with its value from environment
	return re.ReplaceAllStringFunc(content, func(match string) string {
		// Extract the variable name from ${VAR_NAME}
		// match = "${DB_PASSWORD}", varName = "DB_PASSWORD"
		varName := match[2 : len(match)-1]

		// Look up the environment variable
		// Returns empty string if not set
		return os.Getenv(varName)
	})
}

// expandHomePath replaces ~ at the start of a path with the user's home directory.
//
// Example:
//
//	"~/.dbexplorer/config.yml" -> "/home/user/.dbexplorer/config.yml"
func expandHomePath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			// If we can't get home dir, return path unchanged
			return path
		}
		return strings.Replace(path, "~", home, 1)
	}
	return path
}

// applyDefaults sets default values for any fields that weren't specified in config.
//
// This ensures the Config struct always has usable values for optional fields,
// preventing nil pointer issues and providing sensible behavior out of the box.
func applyDefaults(cfg *Config) {
	// Set default driver if not specified
	if cfg.Driver == "" {
		cfg.Driver = DefaultDriver
	}

	// Set default host if not specified
	if cfg.Host == "" {
		cfg.Host = DefaultHost
	}

	// Set default port if not specified (0 means not set for int)
	if cfg.Port == 0 {
		cfg.Port = DefaultPort
	}

	// Set default timeout if not specified
	if cfg.Timeout == 0 {
		cfg.Timeout = DefaultTimeout
	}

	// Set default max results if not specified
	if cfg.MaxResults == 0 {
		cfg.MaxResults = DefaultMaxResults
	}
}

// validate checks that all required configuration fields are present.
//
// Required fields:
//   - User: Must be set for authentication
//   - Database: Must know which database to connect to
//
// Optional fields (have defaults):
//   - Host, Port, Driver, Timeout, MaxResults
//
// Password is technically optional (some DBs allow passwordless local connections)
func validate(cfg *Config) error {
	// --------------------------------------------------
	// Check required: User
	// --------------------------------------------------
	if cfg.User == "" {
		return fmt.Errorf("CONFIG_ERROR: 'user' is required in configuration")
	}

	// --------------------------------------------------
	// Check required: Database
	// --------------------------------------------------
	if cfg.Database == "" {
		return fmt.Errorf("CONFIG_ERROR: 'database' is required in configuration")
	}

	// --------------------------------------------------
	// Validate driver is supported
	// --------------------------------------------------
	validDrivers := map[string]bool{
		"mysql":    true,
		"postgres": true,
	}
	if !validDrivers[cfg.Driver] {
		return fmt.Errorf("CONFIG_ERROR: Unsupported driver '%s'. Supported: mysql, postgres", cfg.Driver)
	}

	return nil
}
