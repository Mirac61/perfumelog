package perfume_test

import (
	"errors"
	"perfumelog/internal/perfume"
	"testing"
)

func TestComboValidation(t *testing.T) {
	three := 3
	six := 6

	cases := []struct {
		name    string
		combo   perfume.Combo
		wantErr error
	}{
		{
			name:    "valid",
			combo:   perfume.Combo{FirstPerfumeID: 1, SecondPerfumeID: 2, Rating: &three},
			wantErr: nil,
		},
		{
			name:    "missing first",
			combo:   perfume.Combo{FirstPerfumeID: 0, SecondPerfumeID: 2},
			wantErr: perfume.ErrComboPerfumeRequired,
		},
		{
			name:    "missing second",
			combo:   perfume.Combo{FirstPerfumeID: 1, SecondPerfumeID: 0},
			wantErr: perfume.ErrComboPerfumeRequired,
		},
		{
			name:    "same perfume twice",
			combo:   perfume.Combo{FirstPerfumeID: 1, SecondPerfumeID: 1},
			wantErr: perfume.ErrComboSamePerfume,
		},
		{
			name:    "rating out of range",
			combo:   perfume.Combo{FirstPerfumeID: 1, SecondPerfumeID: 2, Rating: &six},
			wantErr: perfume.ErrLevelInvalid,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.combo.Validate()
			if !errors.Is(err, testCase.wantErr) {
				t.Errorf("got error %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestComboTags(t *testing.T) {
	combo := perfume.Combo{
		Tags: []perfume.Tag{
			{Kind: perfume.TagKindOccasion, Value: "date"},
			{Kind: perfume.TagKindOccasion, Value: "going_out"},
			{Kind: perfume.TagKindSeason, Value: "autumn"},
		},
	}

	if !combo.HasTag(perfume.TagKindOccasion, "date") {
		t.Errorf("got false for date, want true")
	}
	if combo.HasTag(perfume.TagKindOccasion, "work") {
		t.Errorf("got true for work, want false")
	}

	if len(combo.Occasions()) != 2 {
		t.Errorf("got %d occasions, want 2", len(combo.Occasions()))
	}
	if len(combo.Seasons()) != 1 {
		t.Errorf("got %d seasons, want 1", len(combo.Seasons()))
	}
}
