package store_test

import (
	"context"
	"errors"
	"perfumelog/internal/perfume"
	"perfumelog/internal/store"
	"testing"
)

func createTestPerfumes(t *testing.T, perfumes *store.PerfumeStore, userID int64) (int64, int64, int64) {
	t.Helper()
	ctx := context.Background()
	testPerfume := func(name, brand string) perfume.Perfume {
		return perfume.Perfume{
			Name:       name,
			Brand:      brand,
			BottleKind: perfume.BottleKindBottle,
			FillLevel:  perfume.FillLevelFull,
			Source:     perfume.SourceManual,
		}
	}

	firstID, err := perfumes.Create(ctx, userID, testPerfume("Aventus", "Creed"))
	if err != nil {
		t.Fatalf("create perfume 1: %v", err)
	}
	secondID, err := perfumes.Create(ctx, userID, testPerfume("BR540", "Kurkdjian"))
	if err != nil {
		t.Fatalf("create perfume 2: %v", err)
	}
	thirdID, err := perfumes.Create(ctx, userID, testPerfume("Layton", "Parfums de Marly"))
	if err != nil {
		t.Fatalf("create perfume 3: %v", err)
	}
	return firstID, secondID, thirdID
}

func TestComboUniquePairAndDuplicates(t *testing.T) {
	database := openTestStore(t)
	perfumes := store.NewPerfumeStore(database.DB())
	combos := store.NewComboStore(database.DB(), perfumes)
	ctx := context.Background()

	createTestUser(t, database.DB(), 1)
	createTestUser(t, database.DB(), 2)

	firstID, secondID, _ := createTestPerfumes(t, perfumes, 1)

	// Foreign perfume belonging to user 2
	foreignID, err := perfumes.Create(ctx, 2, perfume.Perfume{
		Name:       "Foreign",
		Brand:      "Other",
		BottleKind: perfume.BottleKindBottle,
		FillLevel:  perfume.FillLevelFull,
		Source:     perfume.SourceManual,
	})
	if err != nil {
		t.Fatalf("create foreign perfume: %v", err)
	}

	// Foreign perfume rejected
	_, err = combos.Create(ctx, 1, perfume.Combo{FirstPerfumeID: firstID, SecondPerfumeID: foreignID})
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("got %v for foreign perfume combo, want ErrNotFound", err)
	}

	// Create valid combo
	rating := 5
	_, err = combos.Create(ctx, 1, perfume.Combo{
		FirstPerfumeID:  firstID,
		SecondPerfumeID: secondID,
		Rating:          &rating,
		Note:            "Top Kombination für Abends",
	})
	if err != nil {
		t.Fatalf("create combo: %v", err)
	}

	// Duplicate in reverse order (second, first) must fail with ErrComboDuplicate
	_, err = combos.Create(ctx, 1, perfume.Combo{FirstPerfumeID: secondID, SecondPerfumeID: firstID})
	if !errors.Is(err, store.ErrComboDuplicate) {
		t.Errorf("got error %v for reverse duplicate, want ErrComboDuplicate", err)
	}

	// Duplicate in same order (first, second) must fail
	_, err = combos.Create(ctx, 1, perfume.Combo{FirstPerfumeID: firstID, SecondPerfumeID: secondID})
	if !errors.Is(err, store.ErrComboDuplicate) {
		t.Errorf("got error %v for direct duplicate, want ErrComboDuplicate", err)
	}
}

func TestComboGetUpdateAndList(t *testing.T) {
	database := openTestStore(t)
	perfumes := store.NewPerfumeStore(database.DB())
	combos := store.NewComboStore(database.DB(), perfumes)
	ctx := context.Background()

	createTestUser(t, database.DB(), 1)
	createTestUser(t, database.DB(), 2)

	firstID, secondID, thirdID := createTestPerfumes(t, perfumes, 1)

	rating := 5
	comboID, err := combos.Create(ctx, 1, perfume.Combo{
		FirstPerfumeID:  firstID,
		SecondPerfumeID: secondID,
		Rating:          &rating,
		Note:            "Top Kombination für Abends",
		Tags: []perfume.Tag{
			{Kind: perfume.TagKindOccasion, Value: "date"},
			{Kind: perfume.TagKindSeason, Value: "autumn"},
		},
	})
	if err != nil {
		t.Fatalf("create combo: %v", err)
	}

	combo, err := combos.Get(ctx, 1, comboID)
	if err != nil {
		t.Fatalf("get combo: %v", err)
	}
	if combo.FirstPerfume.Name != "Aventus" || combo.SecondPerfume.Name != "BR540" {
		t.Errorf("got perfumes %q and %q, want Aventus and BR540", combo.FirstPerfume.Name, combo.SecondPerfume.Name)
	}

	byPair, err := combos.GetByPair(ctx, 1, secondID, firstID)
	if err != nil || byPair.ID != comboID {
		t.Errorf("get by pair reverse: got %v (id %d), want id %d", err, byPair.ID, comboID)
	}

	// User 2 cannot access user 1's combo
	_, err = combos.Get(ctx, 2, comboID)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("got %v for user 2 accessing user 1 combo, want ErrNotFound", err)
	}

	// Update combo
	newRating := 4
	combo.Rating = &newRating
	combo.SecondPerfumeID = thirdID
	combo.Note = "Geändert auf Layton"
	if err := combos.Update(ctx, 1, combo); err != nil {
		t.Fatalf("update combo: %v", err)
	}

	updated, err := combos.Get(ctx, 1, comboID)
	if err != nil || updated.SecondPerfume.Name != "Layton" || *updated.Rating != 4 {
		t.Errorf("got updated %+v, want Layton and rating 4", updated)
	}

	list, err := combos.List(ctx, 1)
	if err != nil || len(list) != 1 {
		t.Errorf("got %d combos, want 1", len(list))
	}
}

func TestComboCascadeDeleteOnPerfume(t *testing.T) {
	database := openTestStore(t)
	perfumes := store.NewPerfumeStore(database.DB())
	combos := store.NewComboStore(database.DB(), perfumes)
	ctx := context.Background()

	createTestUser(t, database.DB(), 1)
	firstID, secondID, _ := createTestPerfumes(t, perfumes, 1)

	rating := 5
	comboID, err := combos.Create(ctx, 1, perfume.Combo{
		FirstPerfumeID:  firstID,
		SecondPerfumeID: secondID,
		Rating:          &rating,
	})
	if err != nil {
		t.Fatalf("create combo: %v", err)
	}

	// Deleting perfume firstID cascades to combo
	if err := perfumes.Delete(ctx, 1, firstID); err != nil {
		t.Fatalf("delete perfume: %v", err)
	}

	_, err = combos.Get(ctx, 1, comboID)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("got %v after perfume deletion, want ErrNotFound", err)
	}
}
