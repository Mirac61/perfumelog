package layering_test

import (
	"perfumelog/internal/layering"
	"perfumelog/internal/perfume"
	"testing"
)

func TestRelatedDirectionsSymmetryAndCompleteness(t *testing.T) {
	allDirections := perfume.Directions()

	for _, dirOne := range allDirections {
		for _, dirTwo := range allDirections {
			if dirOne == dirTwo {
				continue
			}
			relOne := isRelated(dirOne, dirTwo)
			relTwo := isRelated(dirTwo, dirOne)
			if relOne != relTwo {
				t.Errorf("asymmetry between %s and %s: rel(%s, %s)=%v, rel(%s, %s)=%v",
					dirOne, dirTwo, dirOne, dirTwo, relOne, dirTwo, dirOne, relTwo)
			}
		}
	}
}

func isRelated(dirOne, dirTwo perfume.Direction) bool {
	perfumeOne := perfume.Perfume{ID: 1, Name: "A", Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(dirOne)}}}
	perfumeTwo := perfume.Perfume{ID: 2, Name: "B", Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(dirTwo)}}}
	analysis := layering.AnalyzePair(perfumeOne, perfumeTwo, nil)
	return analysis.Points >= 3
}

func testTargetPerfume() perfume.Perfume {
	return perfume.Perfume{
		ID:   1,
		Name: "Aventus",
		Tags: []perfume.Tag{
			{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionCitrusFresh)},
		},
		Notes: []perfume.Note{
			{Layer: perfume.LayerTop, Name: "Bergamotte"},
			{Layer: perfume.LayerBase, Name: "Zeder"},
		},
	}
}

func TestSuggestPartnersDirectionRules(t *testing.T) {
	target := testTargetPerfume()

	partnerSameDir := perfume.Perfume{
		ID:   2,
		Name: "Elysium",
		Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionCitrusFresh)}},
	}
	partnerRelatedDir := perfume.Perfume{
		ID:   3,
		Name: "Green Irish Tweed",
		Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionGreenAromatic)}},
	}
	partnerUnrelated := perfume.Perfume{
		ID:   4,
		Name: "Unrelated",
		Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionLeather)}},
	}

	candidates := layering.SuggestPartners(target, []perfume.Perfume{partnerSameDir, partnerRelatedDir, partnerUnrelated}, nil)
	if len(candidates) != 2 {
		t.Fatalf("got %d candidates, want 2", len(candidates))
	}
	if candidates[0].Points < 3 || candidates[1].Points < 3 {
		t.Errorf("expected direction points >= 3, got %d and %d", candidates[0].Points, candidates[1].Points)
	}
}

func TestSuggestPartnersNoteRules(t *testing.T) {
	target := testTargetPerfume()

	partnerSharedBase := perfume.Perfume{
		ID:    4,
		Name:  "Cedarwood Secret",
		Notes: []perfume.Note{{Layer: perfume.LayerBase, Name: "Cedar"}},
	}
	partnerSharedOther := perfume.Perfume{
		ID:    5,
		Name:  "Earl Grey",
		Notes: []perfume.Note{{Layer: perfume.LayerHeart, Name: "Bergamot"}},
	}

	baseCandidates := layering.SuggestPartners(target, []perfume.Perfume{partnerSharedBase}, nil)
	if len(baseCandidates) != 1 || baseCandidates[0].Points < 2 {
		t.Fatalf("expected shared base candidate with >= 2 points")
	}

	otherCandidates := layering.SuggestPartners(target, []perfume.Perfume{partnerSharedOther}, nil)
	if len(otherCandidates) != 1 || otherCandidates[0].Points < 1 {
		t.Fatalf("expected shared note candidate with >= 1 point")
	}
}

func TestSuggestPartnersBonuses(t *testing.T) {
	target := testTargetPerfume()
	four := 4

	partnerVanilla := perfume.Perfume{
		ID:    6,
		Name:  "Vanilla Vibes",
		Tags:  []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionCitrusFresh)}},
		Notes: []perfume.Note{{Layer: perfume.LayerBase, Name: "Vanille"}},
	}
	partnerFavorite := perfume.Perfume{
		ID:     7,
		Name:   "Fav Wood",
		Tags:   []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionGreenAromatic)}},
		Liking: &four,
	}

	vanillaCandidates := layering.SuggestPartners(target, []perfume.Perfume{partnerVanilla}, nil)
	if len(vanillaCandidates) != 1 || vanillaCandidates[0].Points != 4 {
		t.Errorf("got %v, want 4 points for same dir + vanilla", vanillaCandidates)
	}

	favCandidates := layering.SuggestPartners(target, []perfume.Perfume{partnerFavorite}, nil)
	if len(favCandidates) != 1 || favCandidates[0].Points != 4 {
		t.Errorf("got %v, want 4 points for same dir + favorite", favCandidates)
	}
}

func TestSuggestPartnersExclusions(t *testing.T) {
	sil4 := 4
	target := perfume.Perfume{
		ID:         1,
		Name:       "Paragon",
		Brand:      "Initio",
		OwnSillage: &sil4,
		Tags:       []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}},
	}

	same := perfume.Perfume{ID: 1, Name: "Paragon", Brand: "Initio"}
	empty := perfume.Perfume{
		ID:        2,
		Name:      "Empty Wood",
		FillLevel: perfume.FillLevelEmpty,
		Tags:      []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}},
	}
	dupe := perfume.Perfume{
		ID:          3,
		Name:        "Vintage Radio",
		Brand:       "Lattafa",
		DupeOfName:  "Paragon",
		DupeOfBrand: "Initio",
		Tags:        []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}},
	}
	bothHighSillage := perfume.Perfume{
		ID:         4,
		Name:       "Strong Beast",
		OwnSillage: &sil4,
		Tags:       []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}},
	}
	alreadySaved := perfume.Perfume{
		ID:   5,
		Name: "Saved Wood",
		Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}},
	}

	savedPairs := map[[2]int64]bool{
		layering.PairKey(target.ID, alreadySaved.ID): true,
	}

	all := []perfume.Perfume{same, empty, dupe, bothHighSillage, alreadySaved}
	candidates := layering.SuggestPartners(target, all, savedPairs)
	if len(candidates) != 0 {
		t.Errorf("got %d candidates, want 0 (all should be excluded)", len(candidates))
	}
}

func TestRecommendOrder(t *testing.T) {
	long5 := 5
	long3 := 3
	sil4 := 4
	sil2 := 2

	cases := []struct {
		name          string
		first         perfume.Perfume
		second        perfume.Perfume
		wantFirstID   int64
		wantHasReason bool
	}{
		{
			name:          "longevity decides first",
			first:         perfume.Perfume{ID: 1, Name: "A", OwnLongevity: &long5},
			second:        perfume.Perfume{ID: 2, Name: "B", OwnLongevity: &long3},
			wantFirstID:   1,
			wantHasReason: true,
		},
		{
			name:          "sillage breaks longevity tie",
			first:         perfume.Perfume{ID: 1, Name: "A", OwnLongevity: &long5, OwnSillage: &sil2},
			second:        perfume.Perfume{ID: 2, Name: "B", OwnLongevity: &long5, OwnSillage: &sil4},
			wantFirstID:   2,
			wantHasReason: true,
		},
		{
			name:          "concentration breaks sillage tie",
			first:         perfume.Perfume{ID: 1, Name: "A", OwnLongevity: &long5, OwnSillage: &sil4, Concentration: perfume.ConcentrationEDT},
			second:        perfume.Perfume{ID: 2, Name: "B", OwnLongevity: &long5, OwnSillage: &sil4, Concentration: perfume.ConcentrationParfum},
			wantFirstID:   2,
			wantHasReason: true,
		},
		{
			name:          "missing metrics give no advice",
			first:         perfume.Perfume{ID: 1, Name: "A"},
			second:        perfume.Perfume{ID: 2, Name: "B"},
			wantFirstID:   0,
			wantHasReason: false,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			advice := layering.RecommendOrder(testCase.first, testCase.second)
			if advice.FirstID != testCase.wantFirstID {
				t.Errorf("got first ID %d, want %d", advice.FirstID, testCase.wantFirstID)
			}
			if (advice.Reason != "") != testCase.wantHasReason {
				t.Errorf("got reason %q, wantHasReason %v", advice.Reason, testCase.wantHasReason)
			}
		})
	}
}

func TestAnalyzePairWarning(t *testing.T) {
	sil4 := 4
	perfumeOne := perfume.Perfume{ID: 1, Name: "A", OwnSillage: &sil4}
	perfumeTwo := perfume.Perfume{ID: 2, Name: "B", OwnSillage: &sil4}

	analysis := layering.AnalyzePair(perfumeOne, perfumeTwo, nil)
	if analysis.Warning == "" {
		t.Errorf("got empty warning for two high sillage perfumes, want warning")
	}
}

func TestAnalyzePairHarmonyDaring(t *testing.T) {
	sil4 := 4
	asad := perfume.Perfume{
		ID:         1,
		Name:       "Asad",
		OwnSillage: &sil4,
		Tags:       []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionSpicy)}},
		Notes: []perfume.Note{
			{Layer: perfume.LayerBase, Name: "Labdanum"},
			{Layer: perfume.LayerHeart, Name: "Patschuli"},
		},
	}
	blackAoud := perfume.Perfume{
		ID:         2,
		Name:       "Black Aoud",
		OwnSillage: &sil4,
		Tags:       []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionOud)}},
		Notes: []perfume.Note{
			{Layer: perfume.LayerBase, Name: "Labdanum"},
			{Layer: perfume.LayerHeart, Name: "Patschuli"},
		},
	}

	analysis := layering.AnalyzePair(asad, blackAoud, nil)
	if analysis.Verdict != layering.VerdictDaring {
		t.Errorf("got verdict %q, want %q", analysis.Verdict, layering.VerdictDaring)
	}
	if analysis.Score != 3 {
		t.Errorf("got score %d, want 3", analysis.Score)
	}
	if len(analysis.Pros) == 0 {
		t.Errorf("expected pros, got empty")
	}
	if len(analysis.Cons) == 0 {
		t.Errorf("expected cons, got empty")
	}
}

func TestAnalyzePairHarmonyRecommended(t *testing.T) {
	sil4 := 4
	sil2 := 2
	fresh := perfume.Perfume{
		ID:         1,
		Name:       "Cedrat",
		OwnSillage: &sil4,
		Tags:       []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionCitrusFresh)}},
		Notes:      []perfume.Note{{Layer: perfume.LayerBase, Name: "Zeder"}},
	}
	rich := perfume.Perfume{
		ID:         2,
		Name:       "Tobacco Wood",
		OwnSillage: &sil2,
		Tags:       []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}},
		Notes:      []perfume.Note{{Layer: perfume.LayerBase, Name: "Zeder"}},
	}

	analysis := layering.AnalyzePair(fresh, rich, nil)
	if analysis.Verdict != layering.VerdictRecommended {
		t.Errorf("got verdict %q, want %q", analysis.Verdict, layering.VerdictRecommended)
	}
	if analysis.Score != 5 {
		t.Errorf("got score %d, want 5", analysis.Score)
	}
}

func TestAnalyzePairHarmonyNotRecommended(t *testing.T) {
	sil5 := 5
	sil2 := 2
	long5 := 5
	long2 := 2

	t.Run("clashing directions gives not recommended verdict", func(t *testing.T) {
		aquatic := perfume.Perfume{
			ID:   1,
			Name: "Ocean",
			Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionAquatic)}},
		}
		gourmand := perfume.Perfume{
			ID:   2,
			Name: "Chocolate Sweet",
			Tags: []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionSweetGourmand)}},
		}

		analysis := layering.AnalyzePair(aquatic, gourmand, nil)
		if analysis.Verdict != layering.VerdictNotRecommended {
			t.Errorf("got verdict %q, want %q", analysis.Verdict, layering.VerdictNotRecommended)
		}
		if analysis.Score > 2 {
			t.Errorf("got score %d, want <= 2", analysis.Score)
		}
	})

	t.Run("dominance discrepancy gives not recommended verdict", func(t *testing.T) {
		beast := perfume.Perfume{
			ID:           1,
			Name:         "Red Beast",
			OwnSillage:   &sil5,
			OwnLongevity: &long5,
			Tags:         []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionSmoky)}},
		}
		delicate := perfume.Perfume{
			ID:           2,
			Name:         "Fresh Water",
			OwnSillage:   &sil2,
			OwnLongevity: &long2,
			Tags:         []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionCitrusFresh)}},
		}

		analysis := layering.AnalyzePair(beast, delicate, nil)
		if analysis.Verdict != layering.VerdictNotRecommended {
			t.Errorf("got verdict %q, want %q", analysis.Verdict, layering.VerdictNotRecommended)
		}
	})
}
