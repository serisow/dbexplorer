# DBExplorer — Claude Code Context

> READ-ONLY database exploration CLI tool. Philosophy: **SIMPLE · SAFE · UNIVERSAL**

## Quick Facts

- **Language**: Go 1.25
- **Status**: MVP complete, needs tests
- **Build**: `make build` → `./bin/dbexplorer`
- **Spec**: `docs/SPEC-DBEXPLORER.md` (full requirements)
- **Progress**: `docs/DEVLOG.md` (session history)

## Architecture (6 packages)

```
cmd/dbexplorer/main.go     → CLI flags, entry point
internal/config/           → YAML + ${ENV_VAR} expansion
internal/security/         → READ-ONLY whitelist (CRITICAL)
internal/database/         → Driver interface + MySQL impl
internal/output/           → JSON, Table, CSV formatters
internal/explorer/         → Orchestration layer
```

## Key Design Decisions

1. **Whitelist security** — Only SELECT, SHOW, DESCRIBE, EXPLAIN allowed
2. **Interface-first** — `Driver` and `Formatter` are interfaces for extensibility
3. **Factory pattern** — `NewDriver("mysql")`, `NewFormatter("json")`
4. **Auto-limit** — Adds `LIMIT 1000` if missing (safety)
5. **Env var support** — `password: ${DB_PASSWORD}` in YAML configs

## File Edit Guide

| To modify... | Edit |
|--------------|------|
| CLI flags/help | `cmd/dbexplorer/main.go` |
| Allowed SQL commands | `internal/security/validator.go` (allowedCommands map) |
| JSON output structure | `internal/output/formatter.go` (response types) |
| Add PostgreSQL | Create `internal/database/postgres.go`, update factory in `driver.go` |

## Code Conventions

- **Comment heavily** — Every file has header, every function documented
- **Error prefixes** — `CONFIG_ERROR:`, `SQL_ERROR:`, `SECURITY:`, `CONNECTION_FAILED:`
- **JSON responses** — Always include `"success": true/false`
- **No magic** — Constants defined at top of files with comments

## Commands

```bash
make build          # Build binary
make test           # Run tests
make install        # Install to /usr/local/bin
./bin/dbexplorer -h # Show help
```

## TODO (priority order)

1. Unit tests for `security/validator.go`
2. Integration test with real MySQL
3. PostgreSQL driver (`internal/database/postgres.go`)

## Don't Forget

- Security validation happens BEFORE database query (in `explorer.go`)
- `tablewriter` pinned to v0.0.5 (v1.x has breaking API changes)
- Config supports `~/.dbexplorer/default.yml` as default path
