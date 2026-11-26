package store_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"perfumelog/internal/perfume"
	"perfumelog/internal/store"
	"testing"
	"time"
)

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store öffnen: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func createTestUser(t *testing.T, db *sql.DB, id int64) {
	t.Helper()
	_, err := db.ExecContext(context.Background(),
		`INSERT INTO users (id, email, password_hash, created_at) VALUES (?, ?, 'x', ?)`,
		id, fmt.Sprintf("user%d@example.com", id), time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		t.Fatalf("user anlegen: %v", err)
	}
}

func TestPerfumeRoundtrip(t *testing.T) {
	database := openTestStore(t)
	perfumes := store.NewPerfumeStore(database.DB())
	ctx := context.Background()
	createTestUser(t, database.DB(), 1)

	liking := 4
	p := perfume.Perfume{
		Name:          "Bleu de Chanel",
		Brand:         "Chanel",
		Concentration: perfume.ConcentrationEDP,
		BottleKind:    perfume.BottleKindBottle,
		FillLevel:     perfume.FillLevelFull,
		Source:        perfume.SourceManual,
		Liking:        &liking,
		Notes: []perfume.Note{
			{Layer: perfume.LayerTop, Name: "Bergamotte"},
			{Layer: perfume.LayerBase, Name: "Moschus"},
		},
		Tags: []perfume.Tag{
			{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)},
			{Kind: perfume.TagKindSeason, Value: string(perfume.SeasonWinter)},
		},
	}

	id, err := perfumes.Create(ctx, 1, p)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := perfumes.Get(ctx, 1, id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Name != "Bleu de Chanel" {
		t.Fatalf("Name = %q, want %q", got.Name, "Bleu de Chanel")
	}
	if len(got.Notes) != 2 {
		t.Fatalf("len(Notes) = %d, want 2", len(got.Notes))
	}
	if len(got.Tags) != 2 {
		t.Fatalf("len(Tags) = %d, want 2", len(got.Tags))
	}
	if got.Liking == nil || *got.Liking != 4 {
		t.Fatalf("Liking = %v, want 4", got.Liking)
	}

	got.Name = "Bleu de Chanel EDP"
	got.Notes = []perfume.Note{{Layer: perfume.LayerTop, Name: "Zitrone"}}
	if err := perfumes.Update(ctx, 1, got); err != nil {
		t.Fatalf("Update: %v", err)
	}
	updated, err := perfumes.Get(ctx, 1, id)
	if err != nil {
		t.Fatalf("Get nach Update: %v", err)
	}
	if updated.Name != "Bleu de Chanel EDP" {
		t.Fatalf("Name = %q, want %q", updated.Name, "Bleu de Chanel EDP")
	}
	if len(updated.Notes) != 1 {
		t.Fatalf("len(Notes) = %d, want 1", len(updated.Notes))
	}

	if err := perfumes.Delete(ctx, 1, id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := perfumes.Get(ctx, 1, id); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Get nach Delete = %v, want ErrNotFound", err)
	}
}

func TestPerfumeIsolation(t *testing.T) {
	database := openTestStore(t)
	perfumes := store.NewPerfumeStore(database.DB())
	ctx := context.Background()
	createTestUser(t, database.DB(), 1)
	createTestUser(t, database.DB(), 2)

	id, err := perfumes.Create(ctx, 1, perfume.Perfume{
		Name:       "A",
		Brand:      "A",
		BottleKind: perfume.BottleKindBottle,
		FillLevel:  perfume.FillLevelFull,
		Source:     perfume.SourceManual,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := perfumes.Get(ctx, 2, id); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Get mit fremder userID = %v, want ErrNotFound", err)
	}
	if err := perfumes.Delete(ctx, 2, id); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Delete mit fremder userID = %v, want ErrNotFound", err)
	}
}
