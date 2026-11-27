package recommend_test

import (
	"perfumelog/internal/perfume"
	"perfumelog/internal/recommend"
	"testing"
)

func TestCombosOnlyHighRating(t *testing.T) {
	three := 3
	lowRatedCombo := perfume.Combo{
		ID: 2,
		FirstPerfume: perfume.Perfume{
			ID:   1,
			Name: "Wood",
			Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}},
		},
		SecondPerfume: perfume.Perfume{
			ID:   2,
			Name: "Citrus",
			Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionCitrusFresh)}},
		},
		Rating: &three,
	}

	got := recommend.Combos([]perfume.Combo{lowRatedCombo}, recommend.Request{})
	if len(got) != 0 {
		t.Errorf("got %d combos, want 0 for rating 3", len(got))
	}
}

func TestCombosExcludesEmptyBottles(t *testing.T) {
	five := 5
	emptyBottleCombo := perfume.Combo{
		ID: 3,
		FirstPerfume: perfume.Perfume{
			ID:        3,
			Name:      "Empty",
			FillLevel: perfume.FillLevelEmpty,
			Tags:      []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionFloral)}},
		},
		SecondPerfume: perfume.Perfume{
			ID:   2,
			Name: "Citrus",
			Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionCitrusFresh)}},
		},
		Rating: &five,
	}

	got := recommend.Combos([]perfume.Combo{emptyBottleCombo}, recommend.Request{})
	if len(got) != 0 {
		t.Errorf("got %d combos, want 0 for empty bottle", len(got))
	}
}

func TestCombosFiltering(t *testing.T) {
	five := 5
	four := 4

	pWood := perfume.Perfume{
		ID:   1,
		Name: "Wood Perfume",
		Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}},
	}
	pCitrus := perfume.Perfume{
		ID:   2,
		Name: "Citrus Perfume",
		Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionCitrusFresh)}},
	}
	pFloral := perfume.Perfume{
		ID:   4,
		Name: "Floral Perfume",
		Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionFloral)}},
	}

	validCombo := perfume.Combo{
		ID:            1,
		FirstPerfume:  pWood,
		SecondPerfume: pCitrus,
		Rating:        &five,
		Tags: []perfume.Tag{
			{Kind: perfume.TagKindOccasion, Value: string(perfume.OccasionDate)},
			{Kind: perfume.TagKindSeason, Value: string(perfume.SeasonAutumn)},
		},
	}

	allSeasonCombo := perfume.Combo{
		ID:            4,
		FirstPerfume:  pWood,
		SecondPerfume: pFloral,
		Rating:        &four,
		Tags: []perfume.Tag{
			{Kind: perfume.TagKindOccasion, Value: string(perfume.OccasionDate)},
		},
	}

	allCombos := []perfume.Combo{validCombo, allSeasonCombo}

	cases := []struct {
		name    string
		request recommend.Request
		wantLen int
		wantID  int64
	}{
		{
			name:    "matches occasion and season",
			request: recommend.Request{Occasion: perfume.OccasionDate, Season: perfume.SeasonAutumn},
			wantLen: 2,
			wantID:  1,
		},
		{
			name:    "all-rounder matches any occasion",
			request: recommend.Request{Occasion: "", Season: perfume.SeasonAutumn},
			wantLen: 2,
			wantID:  1,
		},
		{
			name:    "mismatched season leaves all-season combo",
			request: recommend.Request{Occasion: perfume.OccasionDate, Season: perfume.SeasonWinter},
			wantLen: 1,
			wantID:  4,
		},
		{
			name:    "direction matches if one perfume has it",
			request: recommend.Request{Occasion: perfume.OccasionDate, Season: perfume.SeasonAutumn, Direction: perfume.DirectionCitrusFresh},
			wantLen: 1,
			wantID:  1,
		},
		{
			name:    "direction missing in both yields nothing",
			request: recommend.Request{Occasion: perfume.OccasionDate, Season: perfume.SeasonAutumn, Direction: perfume.DirectionLeather},
			wantLen: 0,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := recommend.Combos(allCombos, testCase.request)
			if len(got) != testCase.wantLen {
				t.Fatalf("got %d combos, want %d", len(got), testCase.wantLen)
			}
			if testCase.wantLen > 0 && got[0].ID != testCase.wantID {
				t.Errorf("got first combo ID %d, want %d", got[0].ID, testCase.wantID)
			}
		})
	}
}
