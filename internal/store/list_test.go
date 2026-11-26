package store_test

import (
	"context"
	"perfumelog/internal/perfume"
	"perfumelog/internal/store"
	"testing"
)

func TestListLoadsWhatTilesShow(t *testing.T) {
	database := openTestStore(t)
	perfumes := store.NewPerfumeStore(database.DB())
	ctx := context.Background()
	createTestUser(t, database.DB(), 1)
	createTestUser(t, database.DB(), 2)

	newPerfume := func(userID int64, name string, direction perfume.Direction, fileName string) {
		t.Helper()
		id, err := perfumes.Create(ctx, userID, perfume.Perfume{
			Name:       name,
			Brand:      "Marke",
			BottleKind: perfume.BottleKindBottle,
			FillLevel:  perfume.FillLevelFull,
			Source:     perfume.SourceManual,
			Notes:      []perfume.Note{{Layer: perfume.LayerTop, Name: name + "note"}},
			Tags:       []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(direction)}},
		})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		if _, err := perfumes.AddPhoto(ctx, userID, id, perfume.Photo{FileName: fileName, Origin: perfume.PhotoOriginOwn}); err != nil {
			t.Fatalf("add photo: %v", err)
		}
	}

	newPerfume(1, "Alpha", perfume.DirectionWoody, "alpha.jpg")
	newPerfume(1, "Beta", perfume.DirectionFloral, "beta.jpg")
	newPerfume(2, "Fremd", perfume.DirectionSpicy, "fremd.jpg")

	listed, err := perfumes.List(ctx, 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(listed) != 2 {
		t.Fatalf("got %d perfumes, want 2", len(listed))
	}

	cases := []struct {
		name      string
		direction perfume.Direction
		fileName  string
	}{
		{name: "Alpha", direction: perfume.DirectionWoody, fileName: "alpha.jpg"},
		{name: "Beta", direction: perfume.DirectionFloral, fileName: "beta.jpg"},
	}

	for i, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertDetails(t, listed[i], testCase.name+"note", testCase.direction, testCase.fileName)
		})
	}
}

func assertDetails(t *testing.T, got perfume.Perfume, note string, direction perfume.Direction, fileName string) {
	t.Helper()
	if len(got.Notes) != 1 || got.Notes[0].Name != note {
		t.Errorf("got notes %v, want %s", got.Notes, note)
	}
	if len(got.Tags) != 1 || got.Tags[0].Value != string(direction) {
		t.Errorf("got tags %v, want %s", got.Tags, direction)
	}
	if len(got.Photos) != 1 || got.Photos[0].FileName != fileName {
		t.Errorf("got photos %v, want %s", got.Photos, fileName)
	}
}
