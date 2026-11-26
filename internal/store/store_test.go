package store_test

import (
	"context"
	"path/filepath"
	"perfumelog/internal/store"
	"testing"
)

func TestBackupRoundtrip(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()

	database, err := store.Open(filepath.Join(dir, "perfumelog.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := database.DB().ExecContext(ctx, `CREATE TABLE probe (name TEXT)`); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := database.DB().ExecContext(ctx, `INSERT INTO probe (name) VALUES ('test')`); err != nil {
		t.Fatalf("insert: %v", err)
	}

	target := filepath.Join(dir, "backup.db")
	if err := database.Backup(ctx, target); err != nil {
		t.Fatalf("Backup: %v", err)
	}
	if err := database.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	restored, err := store.Open(target)
	if err != nil {
		t.Fatalf("Open backup: %v", err)
	}
	t.Cleanup(func() { _ = restored.Close() })

	var name string
	if err := restored.DB().QueryRowContext(ctx, `SELECT name FROM probe`).Scan(&name); err != nil {
		t.Fatalf("select: %v", err)
	}
	if name != "test" {
		t.Fatalf("name = %q, want %q", name, "test")
	}
}
