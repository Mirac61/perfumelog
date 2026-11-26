// Package store öffnet die SQLite-Datenbank und bringt das Schema auf den
// neuesten Stand. Die SQL-Abfragen für die einzelnen Bereiche liegen in den
// Paketen, die sie brauchen (Konten in internal/auth).
package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	_ "modernc.org/sqlite" // registriert den SQLite-Treiber
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	db *sql.DB
}

// Open öffnet die Datenbank und führt ausstehende Migrationen aus.
func Open(path string) (*Store, error) {
	// _pragma gilt für jede neue Verbindung im Pool, nicht nur für die erste.
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}

	store := &Store{db: db}
	if err := store.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return store, nil
}

func (s *Store) Close() error { return s.db.Close() }

// DB macht die Verbindung für andere Pakete zugänglich (z. B. internal/auth).
// Migrationen laufen trotzdem nur über Open.
func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_version (version INTEGER NOT NULL)`); err != nil {
		return err
	}

	var current int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_version`).Scan(&current); err != nil {
		return err
	}

	entries, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool {
		return migrationNumber(entries[i]) < migrationNumber(entries[j])
	})

	for _, name := range entries {
		number := migrationNumber(name)
		if number <= current {
			continue
		}

		body, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if err := applyMigration(ctx, s.db, number, string(body)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func applyMigration(ctx context.Context, db *sql.DB, number int, body string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, body); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_version (version) VALUES (?)`, number); err != nil {
		return err
	}
	return tx.Commit()
}

// migrationNumber liest die führende Nummer aus dem Dateinamen (001_init.sql → 1).
func migrationNumber(name string) int {
	base := name[strings.LastIndex(name, "/")+1:]
	end := 0
	for end < len(base) && base[end] >= '0' && base[end] <= '9' {
		end++
	}
	number, _ := strconv.Atoi(base[:end])
	return number
}
