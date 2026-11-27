package store_test

import (
	"context"
	"path/filepath"
	"perfumelog/internal/store"
	"testing"
)

func TestSeedIdempotent(t *testing.T) {
	database, err := store.Open(filepath.Join(t.TempDir(), "seed_test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer func() { _ = database.Close() }()

	ctx := context.Background()
	const userID = 42

	if _, err := database.DB().ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, created_at) VALUES (?, 'seed@example.com', 'hash', '2026-01-01T00:00:00Z')`,
		userID); err != nil {
		t.Fatalf("insert test user: %v", err)
	}

	createdPerfumes, createdCombos, err := store.Seed(ctx, database.DB(), userID)
	if err != nil {
		t.Fatalf("first seed failed: %v", err)
	}

	if createdPerfumes != 11 {
		t.Errorf("got %d created perfumes, want 11", createdPerfumes)
	}
	if createdCombos != 3 {
		t.Errorf("got %d created combos, want 3", createdCombos)
	}

	// Zweiter Aufruf muss 0 neue erzeugen (idempotent)
	secondPerfumes, secondCombos, err := store.Seed(ctx, database.DB(), userID)
	if err != nil {
		t.Fatalf("second seed failed: %v", err)
	}

	if secondPerfumes != 0 {
		t.Errorf("got %d second run perfumes, want 0", secondPerfumes)
	}
	if secondCombos != 0 {
		t.Errorf("got %d second run combos, want 0", secondCombos)
	}
}
