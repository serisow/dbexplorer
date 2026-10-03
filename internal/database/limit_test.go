package database

import "testing"

// TestEnsureLimit checks that the LIMIT safety net is added to SELECT
// exactly as before, and never to statements that reject it.
func TestEnsureLimit(t *testing.T) {
	cases := []struct {
		query string
		want  string
	}{
		// SELECT: unchanged behavior
		{"SELECT * FROM node", "SELECT * FROM node LIMIT 1000"},
		{"select nid from node", "select nid from node LIMIT 1000"},
		{"SELECT nid FROM node;", "SELECT nid FROM node LIMIT 1000"},
		{"SELECT nid FROM node LIMIT 5", "SELECT nid FROM node LIMIT 5"},
		{"/* c */ SELECT 1", "/* c */ SELECT 1 LIMIT 1000"},
		{"-- c\nSELECT 1", "-- c\nSELECT 1 LIMIT 1000"},
		{"SELECT(1)", "SELECT(1) LIMIT 1000"},

		// EXPLAIN or DESCRIBE of a statement: unchanged behavior
		{"EXPLAIN SELECT * FROM node", "EXPLAIN SELECT * FROM node LIMIT 1000"},
		{"explain select 1", "explain select 1 LIMIT 1000"},
		{"EXPLAIN FORMAT=JSON SELECT 1", "EXPLAIN FORMAT=JSON SELECT 1 LIMIT 1000"},
		{"EXPLAIN EXTENDED SELECT 1", "EXPLAIN EXTENDED SELECT 1 LIMIT 1000"},
		{"EXPLAIN (SELECT 1)", "EXPLAIN (SELECT 1) LIMIT 1000"},
		{"EXPLAIN WITH t AS (SELECT 1) SELECT * FROM t", "EXPLAIN WITH t AS (SELECT 1) SELECT * FROM t LIMIT 1000"},
		{"DESCRIBE SELECT * FROM node", "DESCRIBE SELECT * FROM node LIMIT 1000"},
		{"DESC FORMAT=JSON SELECT 1", "DESC FORMAT=JSON SELECT 1 LIMIT 1000"},

		// SHOW statements that accept LIMIT: unchanged behavior
		{"SHOW WARNINGS", "SHOW WARNINGS LIMIT 1000"},
		{"SHOW ERRORS", "SHOW ERRORS LIMIT 1000"},
		{"SHOW PROFILE", "SHOW PROFILE LIMIT 1000"},
		{"SHOW BINLOG EVENTS", "SHOW BINLOG EVENTS LIMIT 1000"},
		{"SHOW RELAYLOG EVENTS", "SHOW RELAYLOG EVENTS LIMIT 1000"},

		// Statements that reject LIMIT: sent as they are
		{"SHOW TABLES", "SHOW TABLES"},
		{"show tables", "show tables"},
		{"SHOW TABLES;", "SHOW TABLES"},
		{"/* c */ SHOW TABLES", "/* c */ SHOW TABLES"},
		{"SHOW COLUMNS FROM node", "SHOW COLUMNS FROM node"},
		{"SHOW INDEX FROM node", "SHOW INDEX FROM node"},
		{"SHOW CREATE TABLE node", "SHOW CREATE TABLE node"},
		{"SHOW VARIABLES LIKE 'max%'", "SHOW VARIABLES LIKE 'max%'"},
		{"SHOW PROCESSLIST", "SHOW PROCESSLIST"},
		{"SHOW PROFILES", "SHOW PROFILES"},
		{"SHOW COUNT(*) WARNINGS", "SHOW COUNT(*) WARNINGS"},
		{"DESCRIBE node", "DESCRIBE node"},
		{"DESC node", "DESC node"},
		{"desc node nid", "desc node nid"},
		{"EXPLAIN node", "EXPLAIN node"},
		{"EXPLAIN node 't%'", "EXPLAIN node 't%'"},
	}

	for _, c := range cases {
		if got := ensureLimit(c.query, 1000); got != c.want {
			t.Errorf("ensureLimit(%q) = %q, want %q", c.query, got, c.want)
		}
	}
}
