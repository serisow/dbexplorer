# DBExplorer — Specification v1.0

> **Un outil READ-ONLY pour explorer n'importe quelle base de données.**

---

## Philosophie

```
SIMPLE · SAFE · UNIVERSAL
```

- **Simple** — Une commande, un résultat
- **Safe** — READ-ONLY, impossible de modifier les données
- **Universal** — MySQL aujourd'hui, PostgreSQL demain

---

## Interface CLI

### Usage Basique

```bash
# Avec DSN inline
dbexplorer --dsn="user:pass@tcp(host:3306)/database" --sql="SELECT * FROM users LIMIT 10"

# Avec fichier de config
dbexplorer --config=mydb.yml --sql="SELECT * FROM users LIMIT 10"

# Avec config par défaut (~/.dbexplorer/default.yml)
dbexplorer --sql="SELECT * FROM users LIMIT 10"
```

### Commandes Utilitaires

```bash
# Lister les tables
dbexplorer --config=mydb.yml --tables

# Décrire une table
dbexplorer --config=mydb.yml --describe=users

# Schéma complet (toutes les tables + colonnes)
dbexplorer --config=mydb.yml --schema
```

---

## Flags Complets

| Flag | Court | Description | Défaut |
|------|-------|-------------|--------|
| `--config` | `-c` | Chemin vers fichier config YAML | `~/.dbexplorer/default.yml` |
| `--dsn` | `-d` | Connection string directe | - |
| `--sql` | `-q` | Requête SQL à exécuter | - |
| `--tables` | `-t` | Liste toutes les tables | false |
| `--describe` | | Décrit une table (colonnes, types) | - |
| `--schema` | `-s` | Affiche le schéma complet | false |
| `--format` | `-f` | Format de sortie: `json`, `table`, `csv` | `json` |
| `--limit` | `-l` | Limite de résultats (sécurité) | 1000 |
| `--timeout` | | Timeout en secondes | 30 |
| `--verbose` | `-v` | Mode verbeux | false |
| `--help` | `-h` | Aide | - |

---

## Fichier de Configuration

### Format

```yaml
# ~/.dbexplorer/default.yml
# ou
# ./mydb.yml

driver: mysql           # mysql | postgres (futur)
host: localhost
port: 3306
user: readonly_user
password: ${DB_PASSWORD} # Supporte les variables d'environnement
database: drupal

# Options
timeout: 30             # Secondes
max_results: 1000       # Limite de sécurité
```

### Variables d'Environnement

Les credentials peuvent venir de l'environnement :

```yaml
password: ${DB_PASSWORD}
user: ${DB_USER}
host: ${DB_HOST}
```

```bash
export DB_PASSWORD="secret"
dbexplorer --config=mydb.yml --sql="SELECT 1"
```

---

## Output Formats

### JSON (Défaut) — Pour Claude

```bash
$ dbexplorer -q "SELECT uid, name, mail FROM users LIMIT 2"
```

```json
{
  "success": true,
  "query": "SELECT uid, name, mail FROM users LIMIT 2",
  "row_count": 2,
  "columns": ["uid", "name", "mail"],
  "rows": [
    {"uid": 1, "name": "admin", "mail": "admin@example.com"},
    {"uid": 2, "name": "editor", "mail": "editor@example.com"}
  ]
}
```

### Table — Pour Humain

```bash
$ dbexplorer -q "SELECT uid, name, mail FROM users LIMIT 2" -f table
```

```
+-----+---------+---------------------+
| uid | name    | mail                |
+-----+---------+---------------------+
|   1 | admin   | admin@example.com   |
|   2 | editor  | editor@example.com  |
+-----+---------+---------------------+
2 rows
```

### CSV — Pour Export

```bash
$ dbexplorer -q "SELECT uid, name, mail FROM users LIMIT 2" -f csv
```

```csv
uid,name,mail
1,admin,admin@example.com
2,editor,editor@example.com
```

---

## Commandes Utilitaires

### --tables

```bash
$ dbexplorer --tables
```

```json
{
  "success": true,
  "tables": [
    "cache_config",
    "cache_data",
    "node",
    "node_field_data",
    "users",
    "users_field_data"
  ]
}
```

### --describe=TABLE

```bash
$ dbexplorer --describe=users
```

```json
{
  "success": true,
  "table": "users",
  "columns": [
    {"name": "uid", "type": "int unsigned", "nullable": false, "key": "PRI"},
    {"name": "uuid", "type": "varchar(128)", "nullable": false, "key": "UNI"},
    {"name": "langcode", "type": "varchar(12)", "nullable": false, "key": ""},
    {"name": "name", "type": "varchar(60)", "nullable": true, "key": "UNI"}
  ]
}
```

### --schema

```bash
$ dbexplorer --schema
```

```json
{
  "success": true,
  "database": "drupal",
  "tables": {
    "users": [
      {"name": "uid", "type": "int unsigned"},
      {"name": "uuid", "type": "varchar(128)"}
    ],
    "node": [
      {"name": "nid", "type": "int unsigned"},
      {"name": "vid", "type": "int unsigned"}
    ]
  }
}
```

---

## Sécurité

### READ-ONLY Enforced

L'outil **BLOQUE** toute requête qui n'est pas en lecture :

```
✅ AUTORISÉ          ❌ BLOQUÉ
─────────────────    ─────────────────
SELECT               INSERT
SHOW                 UPDATE
DESCRIBE             DELETE
EXPLAIN              DROP
                     ALTER
                     TRUNCATE
                     CREATE
                     GRANT
                     REVOKE
```

### Erreur de Sécurité

```bash
$ dbexplorer --sql="DELETE FROM users"
```

```json
{
  "success": false,
  "error": "SECURITY: Only read operations allowed (SELECT, SHOW, DESCRIBE, EXPLAIN)",
  "blocked_query": "DELETE FROM users"
}
```

### Limite de Résultats

Si une requête SELECT n'a pas de `LIMIT`, un `LIMIT 1000` est ajouté automatiquement. SHOW et DESCRIBE (ou EXPLAIN d'une table) refusent `LIMIT` : ils sont envoyés tels quels.

```bash
$ dbexplorer --sql="SELECT * FROM huge_table"
# Exécute: SELECT * FROM huge_table LIMIT 1000
```

Override avec `--limit` :

```bash
$ dbexplorer --sql="SELECT * FROM huge_table" --limit=50
```

---

## Gestion des Erreurs

### Format Uniforme

```json
{
  "success": false,
  "error": "Message d'erreur clair",
  "details": "Détails techniques si disponibles"
}
```

### Exemples

```bash
# Erreur de connexion
{
  "success": false,
  "error": "CONNECTION_FAILED: Unable to connect to database",
  "details": "dial tcp 127.0.0.1:3306: connection refused"
}

# Erreur SQL
{
  "success": false,
  "error": "SQL_ERROR: Query execution failed",
  "details": "Error 1146: Table 'drupal.nonexistent' doesn't exist"
}

# Config manquante
{
  "success": false,
  "error": "CONFIG_ERROR: Configuration file not found",
  "details": "Path: ./nonexistent.yml"
}
```

---

## Architecture Code

```
dbexplorer/
├── cmd/
│   └── dbexplorer/
│       └── main.go              # Point d'entrée CLI
├── internal/
│   ├── config/
│   │   ├── config.go            # Parsing YAML + env vars
│   │   └── config_test.go
│   ├── database/
│   │   ├── driver.go            # Interface Driver
│   │   ├── mysql.go             # Implémentation MySQL
│   │   ├── postgres.go          # Implémentation PostgreSQL (futur)
│   │   └── database_test.go
│   ├── security/
│   │   ├── validator.go         # Validation READ-ONLY
│   │   └── validator_test.go
│   ├── output/
│   │   ├── formatter.go         # Interface Formatter
│   │   ├── json.go              # Output JSON
│   │   ├── table.go             # Output Table
│   │   ├── csv.go               # Output CSV
│   │   └── output_test.go
│   └── explorer/
│       ├── explorer.go          # Logique principale
│       └── explorer_test.go
├── configs/
│   └── example.yml              # Exemple de config
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### Interface Driver (Extensibilité)

```go
// internal/database/driver.go

package database

type Driver interface {
    Connect(config *config.Config) error
    Close() error
    Query(sql string) (*QueryResult, error)
    Tables() ([]string, error)
    Describe(table string) ([]Column, error)
    Schema() (map[string][]Column, error)
}

type QueryResult struct {
    Columns  []string
    Rows     []map[string]interface{}
    RowCount int
}

type Column struct {
    Name     string
    Type     string
    Nullable bool
    Key      string
}
```

```go
// internal/database/mysql.go

package database

type MySQLDriver struct {
    db *sql.DB
}

func NewMySQLDriver() Driver {
    return &MySQLDriver{}
}

func (d *MySQLDriver) Connect(cfg *config.Config) error {
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
        cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database)
    
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        return err
    }
    d.db = db
    return d.db.Ping()
}

// ... autres méthodes
```

```go
// internal/database/postgres.go (futur)

package database

type PostgresDriver struct {
    db *sql.DB
}

func NewPostgresDriver() Driver {
    return &PostgresDriver{}
}

// ... implémentation
```

### Factory Pattern

```go
// internal/database/driver.go

func NewDriver(driverName string) (Driver, error) {
    switch driverName {
    case "mysql":
        return NewMySQLDriver(), nil
    case "postgres":
        return NewPostgresDriver(), nil
    default:
        return nil, fmt.Errorf("unsupported driver: %s", driverName)
    }
}
```

---

## Exemples pour Claude

### Skill pour Claude Code

```markdown
# .claude/skills/dbexplorer/SKILL.md

# Skill : DBExplorer

## Outil Disponible

Tu as accès à `dbexplorer`, un outil READ-ONLY pour explorer les bases de données.

## Commandes

### Exécuter une requête SQL
```bash
dbexplorer --config=drupal.yml --sql="YOUR SQL QUERY"
```

### Lister les tables
```bash
dbexplorer --config=drupal.yml --tables
```

### Décrire une table
```bash
dbexplorer --config=drupal.yml --describe=TABLE_NAME
```

### Voir le schéma complet
```bash
dbexplorer --config=drupal.yml --schema
```

## Exemples de Requêtes

```bash
# Voir les 10 derniers articles
dbexplorer -c drupal.yml -q "
  SELECT n.nid, n.title, n.created 
  FROM node_field_data n 
  WHERE n.type = 'article' 
  ORDER BY n.created DESC 
  LIMIT 10
"

# Jointure : articles avec leurs auteurs
dbexplorer -c drupal.yml -q "
  SELECT n.title, u.name as author, n.created
  FROM node_field_data n
  LEFT JOIN users_field_data u ON n.uid = u.uid
  WHERE n.type = 'article'
  LIMIT 10
"

# Compter les contenus par type
dbexplorer -c drupal.yml -q "
  SELECT type, COUNT(*) as count 
  FROM node_field_data 
  GROUP BY type
"
```

## Notes

- **READ-ONLY** : Seules les requêtes SELECT, SHOW, DESCRIBE, EXPLAIN sont autorisées
- **Output JSON** par défaut (facile à parser)
- **Limite 1000** résultats par défaut (sécurité)
```

---

## Workflow Complet avec Claude

```
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│   Toi :                                                        │
│   "J'ai un bug sur les commandes Commerce. Utilise onefile     │
│    pour le code et dbexplorer pour voir l'état des données."   │
│                                                                 │
│   Claude :                                                     │
│   $ onefile --config=commerce.yml > commerce_code.txt          │
│   $ dbexplorer -c drupal.yml --describe=commerce_order         │
│   $ dbexplorer -c drupal.yml -q "                              │
│       SELECT order_id, state, total_price__number              │
│       FROM commerce_order                                      │
│       WHERE state = 'draft'                                    │
│       LIMIT 5                                                  │
│     "                                                          │
│                                                                 │
│   "D'après le code et les données, le bug vient de..."         │
│                                                                 │
│   VISION HOLISTIQUE : CODE + DATA + ANALYSE                    │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

## Build & Install

### Makefile

```makefile
.PHONY: build install clean test

BINARY=dbexplorer
VERSION=1.0.0

build:
	go build -ldflags "-X main.Version=$(VERSION)" -o bin/$(BINARY) ./cmd/dbexplorer

install: build
	cp bin/$(BINARY) /usr/local/bin/

clean:
	rm -rf bin/

test:
	go test -v ./...

# Cross-compilation (si besoin)
build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/$(BINARY)-linux-amd64 ./cmd/dbexplorer
	GOOS=darwin GOARCH=amd64 go build -o bin/$(BINARY)-darwin-amd64 ./cmd/dbexplorer
	GOOS=darwin GOARCH=arm64 go build -o bin/$(BINARY)-darwin-arm64 ./cmd/dbexplorer
```

### Installation

```bash
# Clone
git clone https://github.com/you/dbexplorer
cd dbexplorer

# Build
make build

# Install
make install

# Vérifier
dbexplorer --help
```

---

## Résumé

```
┌─────────────────────────────────────────────────────────────────┐
│                    DBEXPLORER — RÉSUMÉ                          │
│                                                                 │
│   QUOI    : Outil CLI pour explorer des bases de données       │
│   POUR    : Claude Code (et toi)                               │
│   COMMENT : Une commande → JSON avec les résultats             │
│                                                                 │
│   SÉCURITÉ :                                                   │
│   ✓ READ-ONLY (SELECT, SHOW, DESCRIBE, EXPLAIN seulement)      │
│   ✓ Limite de résultats (1000 par défaut)                      │
│   ✓ Timeout (30s par défaut)                                   │
│   ✓ Credentials via env vars (pas dans le code)                │
│                                                                 │
│   EXTENSIBLE :                                                 │
│   ✓ Interface Driver pour ajouter PostgreSQL, SQLite, etc.     │
│   ✓ Interface Formatter pour ajouter d'autres formats          │
│                                                                 │
│   SIMPLE :                                                     │
│   $ dbexplorer --sql="SELECT * FROM users LIMIT 10"            │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

## Prochaines Étapes

1. **Créer le repo** `dbexplorer`
2. **Implémenter le MVP** (MySQL seulement)
3. **Tester avec Claude Code**
4. **Ajouter PostgreSQL** quand tu en auras besoin
5. **Partager** (GitHub, blog)

---

Tu veux qu'on code le MVP ensemble ?
