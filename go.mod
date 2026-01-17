// ==============================================================================
// DBExplorer - go.mod
// ==============================================================================
// Module definition for the DBExplorer project.
//
// This is a READ-ONLY database exploration tool.
// Philosophy: SIMPLE · SAFE · UNIVERSAL
//
// Dependencies:
// - go-sql-driver/mysql : MySQL database driver
// - yaml.v3             : YAML config file parsing
// - tablewriter         : ASCII table output formatting
// ==============================================================================

module github.com/serisow/dbexplorer

go 1.25.0

require (
	github.com/go-sql-driver/mysql v1.9.3
	github.com/olekukonko/tablewriter v0.0.5
	gopkg.in/yaml.v3 v3.0.1
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/mattn/go-runewidth v0.0.9 // indirect
)
