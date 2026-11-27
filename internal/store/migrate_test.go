package store

import (
	"database/sql"
	"path/filepath"
	"perfumelog/internal/perfume"
	"testing"
	"time"
)

// openBeforeDesignV2 builds a database as the first two migrations left it, with one perfume in it.
func openBeforeDesignV2(t *testing.T, path string) {
	t.Helper()
	database, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = database.Close() }()

	if _, err := database.ExecContext(t.Context(), `CREATE TABLE schema_version (version INTEGER NOT NULL)`); err != nil {
		t.Fatalf("schema_version: %v", err)
	}
	for number, name := range []string{"migrations/001_init.sql", "migrations/002_perfumes.sql"} {
		body, err := migrations.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if err := applyMigration(t.Context(), database, number+1, string(body)); err != nil {
			t.Fatalf("apply %s: %v", name, err)
		}
	}
	if _, err := database.ExecContext(t.Context(), `
		INSERT INTO users (id, email, password_hash, created_at) VALUES (1, 'old@example.com', 'x', '2026-01-01T00:00:00Z');
		INSERT INTO perfumes (id, user_id, name, brand, created_at, updated_at)
		VALUES (1, 1, 'Alter Duft', 'Marke', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("old data: %v", err)
	}
}

func TestExistingPerfumeSurvivesTheMigrations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	openBeforeDesignV2(t, path)

	migrated, err := Open(path)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { _ = migrated.Close() })
	perfumes := NewPerfumeStore(migrated.DB())

	item, err := perfumes.Get(t.Context(), 1, 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if item.MainDirection != "" {
		t.Errorf("got main direction %q, want it empty", item.MainDirection)
	}

	if item.DupeOfName != "" || item.DupeOfBrand != "" {
		t.Errorf("got dupe of %q by %q, want both empty", item.DupeOfName, item.DupeOfBrand)
	}
	if item.RemainingML != nil {
		t.Errorf("got remaining_ml %v, want nil", *item.RemainingML)
	}

	item.MainDirection = perfume.DirectionWoody
	item.DupeOfName = "Paragon"
	item.UpdatedAt = time.Now()
	if err := perfumes.Update(t.Context(), 1, item); err != nil {
		t.Fatalf("update: %v", err)
	}

	saved, err := perfumes.Get(t.Context(), 1, 1)
	if err != nil {
		t.Fatalf("get after update: %v", err)
	}
	if saved.DupeOfName != "Paragon" {
		t.Errorf("got dupe of %q, want %q", saved.DupeOfName, "Paragon")
	}
	if saved.MainDirection != perfume.DirectionWoody || saved.Name != "Alter Duft" {
		t.Errorf("got %q with main direction %q, want %q with %q", saved.Name, saved.MainDirection, "Alter Duft", perfume.DirectionWoody)
	}
}
