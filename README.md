# DBExplorer

**Safe, read-only database exploration from the command line.**

DBExplorer is a CLI tool that provides secure, read-only access to databases. It enforces a strict whitelist of allowed SQL commands, making it impossible to accidentally (or intentionally) modify data. Built with AI assistants and automation in mind.

```bash
dbexplorer -c mydb.yml -q "SELECT * FROM users LIMIT 5" -f table
```
```
+----+-------+------------------+
| id | name  | email            |
+----+-------+------------------+
|  1 | Alice | alice@example.com|
|  2 | Bob   | bob@example.com  |
+----+-------+------------------+
2 rows
```

## Philosophy

- **SIMPLE** — One command, one result. No interactive mode, no complexity.
- **SAFE** — Read-only by design. Write operations are blocked before reaching the database.
- **UNIVERSAL** — Interface-based architecture for easy extension to new databases.

## Features

- **Security-first design** — Whitelist-based validation blocks INSERT, UPDATE, DELETE, DROP, and all other write operations
- **Multiple output formats** — JSON (default), ASCII tables, or CSV
- **Environment variable support** — Use `${DB_PASSWORD}` in config files
- **Auto-limiting** — Adds `LIMIT 1000` to SELECT queries without limits (safety net); SHOW and DESCRIBE reject LIMIT and are sent as they are
- **Schema exploration** — List tables, describe columns, view full schema
- **Machine-readable output** — JSON responses with consistent structure for scripting

## Installation

### From Source (requires Go 1.25+)

```bash
git clone https://github.com/youruser/dbexplorer.git
cd dbexplorer
make build
```

Binary output: `./bin/dbexplorer`

### Install System-Wide

```bash
sudo make install  # Installs to /usr/local/bin
```

### Cross-Compile

```bash
make build-all  # Builds for Linux, macOS, and Windows
```

## Quick Start

### 1. Create a config file

```bash
mkdir -p ~/.dbexplorer
cat > ~/.dbexplorer/default.yml << 'EOF'
driver: mysql
host: localhost
port: 3306
database: myapp
user: ${DB_USER}
password: ${DB_PASSWORD}
EOF
```

### 2. Set credentials

```bash
export DB_USER="myuser"
export DB_PASSWORD="mypassword"
```

### 3. Explore

```bash
# List all tables
dbexplorer --tables

# Describe a table
dbexplorer --describe=users

# Query data
dbexplorer -q "SELECT id, name FROM users WHERE active = 1"
```

## Usage

### Operations

| Flag | Short | Description |
|------|-------|-------------|
| `--sql <query>` | `-q` | Execute a SQL query |
| `--tables` | `-t` | List all tables in the database |
| `--describe <table>` | | Show table structure (columns, types, keys) |
| `--schema` | `-s` | Display complete database schema |

### Connection Options

```bash
# Using config file (recommended)
dbexplorer -c /path/to/config.yml --tables

# Using DSN directly
dbexplorer -d "user:pass@tcp(localhost:3306)/mydb" --tables

# Using default config (~/.dbexplorer/default.yml)
dbexplorer --tables
```

### Output Formats

```bash
dbexplorer -q "SELECT * FROM users" -f json   # Default
dbexplorer -q "SELECT * FROM users" -f table  # Human-readable
dbexplorer -q "SELECT * FROM users" -f csv    # For export
```

### Other Options

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--format` | `-f` | `json` | Output format: json, table, csv |
| `--limit` | `-l` | `1000` | Maximum rows for SELECT queries |
| `--timeout` | | `30` | Query timeout in seconds |
| `--verbose` | `-v` | `false` | Enable verbose output |
| `--version` | | | Show version |
| `--help` | `-h` | | Show help |

## Examples

### Query Data

```bash
# Simple query
dbexplorer -c mydb.yml -q "SELECT * FROM orders WHERE status = 'pending'"

# With custom limit
dbexplorer -c mydb.yml -q "SELECT * FROM logs" --limit=50

# Export to CSV
dbexplorer -c mydb.yml -q "SELECT * FROM users" -f csv > users.csv
```

### Explore Schema

```bash
# List all tables
dbexplorer -c mydb.yml --tables

# Describe specific table
dbexplorer -c mydb.yml --describe=orders

# Full database schema
dbexplorer -c mydb.yml --schema
```

### Scripting with JSON

```bash
# Count rows using jq
dbexplorer -c mydb.yml -q "SELECT COUNT(*) as total FROM orders" | jq '.rows[0].total'

# Check if query succeeded
if dbexplorer -c mydb.yml -q "SELECT 1" | jq -e '.success' > /dev/null; then
    echo "Database is accessible"
fi
```

## Output Formats

### JSON (Default)

Best for: scripting, AI integration, programmatic access

```json
{
  "success": true,
  "query": "SELECT id, name FROM users LIMIT 2",
  "row_count": 2,
  "columns": ["id", "name"],
  "rows": [
    {"id": 1, "name": "Alice"},
    {"id": 2, "name": "Bob"}
  ]
}
```

### Table

Best for: human-readable terminal output

```
+----+-------+
| id | name  |
+----+-------+
|  1 | Alice |
|  2 | Bob   |
+----+-------+
2 rows
```

### CSV

Best for: spreadsheet export, data pipelines

```csv
id,name
1,Alice
2,Bob
```

### Error Responses

All formats return structured errors:

```json
{
  "success": false,
  "error": "SECURITY: Only read operations allowed (SELECT, SHOW, DESCRIBE, EXPLAIN)",
  "blocked_query": "DELETE FROM users"
}
```

## Configuration

### YAML Config File

```yaml
# Database driver
driver: mysql

# Connection details
host: localhost
port: 3306
database: myapp
user: ${DB_USER}
password: ${DB_PASSWORD}

# Optional settings
timeout: 30        # Query timeout in seconds
max_results: 1000  # Safety limit for results
```

### Environment Variables

Use `${VAR_NAME}` syntax anywhere in the config:

```yaml
host: ${DB_HOST}
password: ${DB_PASSWORD}
```

### Config File Locations

1. `--config` flag — explicit path
2. `--dsn` flag — direct connection string (no file needed)
3. `~/.dbexplorer/default.yml` — default location

### DSN Format (MySQL)

```
user:password@tcp(host:port)/database
```

Example:
```bash
dbexplorer -d "root:secret@tcp(localhost:3306)/myapp" --tables
```

## Security

### Whitelist Enforcement

DBExplorer uses a strict whitelist approach. Only these commands are allowed:

| Command | Purpose |
|---------|---------|
| `SELECT` | Query data |
| `SHOW` | View metadata |
| `DESCRIBE` / `DESC` | Table structure |
| `EXPLAIN` | Query execution plans |

**Everything else is blocked**, including:
- `INSERT`, `UPDATE`, `DELETE`
- `DROP`, `ALTER`, `TRUNCATE`
- `CREATE`, `GRANT`, `REVOKE`

### Security Validation Flow

```
User Query → Security Validator → [BLOCKED or ALLOWED] → Database
```

Validation happens **before** the query reaches the database. Even if the database user has write permissions, DBExplorer cannot execute writes.

### SQL Comment Handling

The validator strips comments before checking commands, preventing bypass attempts:

```sql
-- This won't work
/* hidden */ DELETE FROM users;  -- BLOCKED
```

### Best Practices

1. **Use environment variables** for credentials — never hardcode passwords
2. **Set file permissions** on config files — `chmod 600 ~/.dbexplorer/default.yml`
3. **Use a read-only database user** — defense in depth
4. **Trust the whitelist** — but verify with your security team

## Architecture

```
cmd/dbexplorer/main.go     → CLI entry point, flag parsing
internal/config/           → YAML + environment variable expansion
internal/security/         → Whitelist validation (CRITICAL)
internal/database/         → Driver interface + MySQL implementation
internal/output/           → JSON, Table, CSV formatters
internal/explorer/         → High-level orchestration API
```

### Extensibility

Add new databases by implementing the `Driver` interface:

```go
type Driver interface {
    Connect(cfg *config.Config) error
    Close() error
    Query(query string) (*QueryResult, error)
    ListTables() ([]string, error)
    DescribeTable(name string) ([]ColumnInfo, error)
    GetSchema() (map[string][]ColumnInfo, error)
}
```

Add new output formats by implementing the `Formatter` interface:

```go
type Formatter interface {
    FormatQuery(result *database.QueryResult, query string) (string, error)
    FormatTables(tables []string) (string, error)
    FormatDescribe(table string, columns []database.ColumnInfo) (string, error)
    FormatSchema(database string, schema map[string][]database.ColumnInfo) (string, error)
    FormatError(err error) string
}
```

## Supported Databases

| Database | Status | Driver |
|----------|--------|--------|
| MySQL | Supported | `mysql` |
| PostgreSQL | Planned | `postgres` |
| SQLite | Planned | `sqlite` |

## Development

### Build Commands

```bash
make build          # Build binary
make test           # Run tests
make test-coverage  # Tests with coverage report
make lint           # Run go fmt + go vet
make clean          # Remove build artifacts
make help           # Show all targets
```

### Project Files

| File | Purpose |
|------|---------|
| `docs/SPEC-DBEXPLORER.md` | Original specification |
| `docs/DEVLOG.md` | Development session history |
| `CLAUDE.md` | Context for Claude Code AI |
| `configs/example.yml` | Example configuration |

## Error Codes

| Prefix | Meaning |
|--------|---------|
| `CONFIG_ERROR:` | Configuration loading/parsing failed |
| `CONNECTION_FAILED:` | Cannot connect to database |
| `SQL_ERROR:` | Query execution failed |
| `SECURITY:` | Query blocked by security validator |
| `DRIVER_ERROR:` | Database driver initialization failed |

## License

MIT License. See [LICENSE](LICENSE) for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Write tests for new functionality
4. Ensure `make lint` passes
5. Submit a pull request

---

Built with the philosophy that database tools should be **safe by default**.
