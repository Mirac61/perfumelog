package store_test

import (
	"context"
	"perfumelog/internal/perfume"
	"perfumelog/internal/store"
	"testing"
)

func TestOwnPhotoReplacesTheSourceImageAsTitle(t *testing.T) {
	database := openTestStore(t)
	perfumes := store.NewPerfumeStore(database.DB())
	ctx := context.Background()
	createTestUser(t, database.DB(), 1)
	id, err := perfumes.Create(ctx, 1, perfume.Perfume{
		Name: "A", Brand: "B", BottleKind: perfume.BottleKindBottle, FillLevel: perfume.FillLevelFull, Source: perfume.SourceManual,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, photo := range []perfume.Photo{
		{FileName: "source.jpg", Origin: perfume.PhotoOriginSource},
		{FileName: "own-1.jpg", Origin: perfume.PhotoOriginOwn},
		{FileName: "own-2.jpg", Origin: perfume.PhotoOriginOwn},
	} {
		if _, err := perfumes.AddPhoto(ctx, 1, id, photo); err != nil {
			t.Fatalf("add photo: %v", err)
		}
	}

	got, err := perfumes.Get(ctx, 1, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	for i, want := range []string{"own-1.jpg", "own-2.jpg", "source.jpg"} {
		if got.Photos[i].FileName != want {
			t.Errorf("got photo %d %q, want %q", i, got.Photos[i].FileName, want)
		}
	}
}
