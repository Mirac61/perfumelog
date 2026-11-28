package purchase

import (
	"perfumelog/internal/perfume"
	"slices"
	"testing"
)

type checkCase struct {
	name             string
	collection       []perfume.Perfume
	candidate        perfume.Draft
	occasion         perfume.Occasion
	wantVerdict      Verdict
	wantMissing      []perfume.Occasion
	wantMatches      int
	wantEmptyMatches int
	wantEmptyName    string
	wantSharedNotes  []string
}

func TestCheck(t *testing.T) {
	allRounder := owned(
		"Daily",
		[]string{"Bergamotte", "Lavendel", "Zeder"},
		[]perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionGreenAromatic, perfume.DirectionWoody},
		[]perfume.Occasion{perfume.OccasionDaily, perfume.OccasionWork},
	)

	tests := []checkCase{
		{
			name:       "missing sport occasion is a gap",
			collection: []perfume.Perfume{allRounder},
			candidate: draft(
				"Fresh Sport",
				[]string{"Grapefruit", "Minze", "Moschus"},
				[]perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionAquatic},
				nil,
			),
			occasion:    perfume.OccasionSport,
			wantVerdict: VerdictGap,
			wantMissing: []perfume.Occasion{perfume.OccasionSport},
			wantMatches: 1,
		},
		{
			name:       "source occasion can reveal a gap",
			collection: []perfume.Perfume{allRounder},
			candidate: draft(
				"Fresh Sport",
				[]string{"Grapefruit", "Minze", "Moschus"},
				[]perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionAquatic},
				[]perfume.Occasion{perfume.OccasionSport},
			),
			wantVerdict: VerdictGap,
			wantMissing: []perfume.Occasion{perfume.OccasionSport},
			wantMatches: 1,
		},
		{
			name:       "same use and almost the same notes are similar",
			collection: []perfume.Perfume{allRounder},
			candidate: draft(
				"Daily Clone",
				[]string{"Bergamot", "Lavender", "Cedarwood", "Moschus"},
				[]perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionGreenAromatic, perfume.DirectionWoody},
				[]perfume.Occasion{perfume.OccasionDaily},
			),
			wantVerdict:     VerdictSimilar,
			wantMatches:     1,
			wantSharedNotes: []string{"Bergamot", "Lavender", "Cedarwood"},
		},
		{
			name:       "different notes and directions are an addition",
			collection: []perfume.Perfume{allRounder},
			candidate: draft(
				"Dark Evening",
				[]string{"Oud", "Weihrauch", "Leder"},
				[]perfume.Direction{perfume.DirectionOud, perfume.DirectionSmoky, perfume.DirectionLeather},
				[]perfume.Occasion{perfume.OccasionDaily},
			),
			wantVerdict: VerdictAddition,
			wantMatches: 1,
		},
		{
			name:       "a similar profile can fill an occasion gap without being a new scent profile",
			collection: []perfume.Perfume{allRounder},
			candidate: draft(
				"Sporty Daily",
				[]string{"Bergamot", "Lavender", "Cedar"},
				[]perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionGreenAromatic, perfume.DirectionWoody},
				[]perfume.Occasion{perfume.OccasionSport},
			),
			wantVerdict:     VerdictGapSimilar,
			wantMissing:     []perfume.Occasion{perfume.OccasionSport},
			wantMatches:     1,
			wantSharedNotes: []string{"Bergamot", "Lavender", "Cedar"},
		},
		{
			name: "one generic shared note is not enough for a similar verdict",
			collection: []perfume.Perfume{
				owned("Vanilla", []string{"Vanille"}, []perfume.Direction{perfume.DirectionSweetGourmand}, []perfume.Occasion{perfume.OccasionDaily}),
			},
			candidate:   draft("Vanilla Too", []string{"Vanilla"}, []perfume.Direction{perfume.DirectionSweetGourmand}, []perfume.Occasion{perfume.OccasionDaily}),
			wantVerdict: VerdictUnclear,
			wantMatches: 1,
		},
		{
			name:        "without comparable data the verdict stays open",
			collection:  []perfume.Perfume{allRounder},
			candidate:   perfume.Draft{Name: "Unknown", Brand: "Marke"},
			wantVerdict: VerdictUnclear,
		},
		{
			name: "the same empty bottle can be bought again",
			collection: func() []perfume.Perfume {
				empty := owned("Daily", []string{"Bergamotte", "Lavendel", "Zeder"}, []perfume.Direction{perfume.DirectionCitrusFresh}, []perfume.Occasion{perfume.OccasionDaily})
				empty.FillLevel = perfume.FillLevelEmpty
				return []perfume.Perfume{empty}
			}(),
			candidate:     perfume.Draft{Name: "Daily", Brand: "Marke"},
			wantVerdict:   VerdictRepurchase,
			wantEmptyName: "Daily",
		},
		{
			name: "a very similar empty decant suggests buying the old scent again",
			collection: func() []perfume.Perfume {
				empty := owned("Dark Evening", []string{"Oud", "Weihrauch", "Leder"}, []perfume.Direction{perfume.DirectionOud, perfume.DirectionSmoky, perfume.DirectionLeather}, []perfume.Occasion{perfume.OccasionDaily})
				empty.FillLevel = perfume.FillLevelEmpty
				empty.BottleKind = perfume.BottleKindDecant
				return []perfume.Perfume{allRounder, empty}
			}(),
			candidate: draft(
				"Dark Evening Clone",
				[]string{"Oud", "Incense", "Leather"},
				[]perfume.Direction{perfume.DirectionOud, perfume.DirectionSmoky, perfume.DirectionLeather},
				[]perfume.Occasion{perfume.OccasionDaily},
			),
			wantVerdict:      VerdictRepurchaseSimilar,
			wantMatches:      1,
			wantEmptyMatches: 1,
			wantEmptyName:    "Dark Evening",
		},
		{
			name:        "an active bottle with the same identity is already owned",
			collection:  []perfume.Perfume{allRounder},
			candidate:   perfume.Draft{Name: "  daily ", Brand: "Marke"},
			wantVerdict: VerdictOwned,
		},
		{
			name: "an empty sport bottle does not cover the occasion",
			collection: func() []perfume.Perfume {
				emptySport := owned("Old Sport", []string{"Grapefruit"}, []perfume.Direction{perfume.DirectionCitrusFresh}, []perfume.Occasion{perfume.OccasionSport})
				emptySport.FillLevel = perfume.FillLevelEmpty
				return []perfume.Perfume{allRounder, emptySport}
			}(),
			candidate:        draft("Fresh Sport", []string{"Grapefruit", "Minze"}, []perfume.Direction{perfume.DirectionCitrusFresh}, []perfume.Occasion{perfume.OccasionSport}),
			wantVerdict:      VerdictGap,
			wantMissing:      []perfume.Occasion{perfume.OccasionSport},
			wantMatches:      1,
			wantEmptyMatches: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertCheckResult(t, test)
		})
	}
}

func assertCheckResult(t *testing.T, test checkCase) {
	t.Helper()
	got := Check(test.collection, test.candidate, test.occasion)
	if got.Verdict != test.wantVerdict {
		t.Errorf("got verdict %q, want %q", got.Verdict, test.wantVerdict)
	}
	if !slices.Equal(got.MissingOccasions, test.wantMissing) {
		t.Errorf("got missing occasions %v, want %v", got.MissingOccasions, test.wantMissing)
	}
	if len(got.Matches) != test.wantMatches {
		t.Fatalf("got %d matches, want %d", len(got.Matches), test.wantMatches)
	}
	if len(got.EmptyMatches) != test.wantEmptyMatches {
		t.Errorf("got %d empty matches, want %d", len(got.EmptyMatches), test.wantEmptyMatches)
	}
	assertEmptyName(t, got, test.wantEmptyName)
	if test.wantSharedNotes == nil {
		return
	}
	if !slices.Equal(got.Matches[0].SharedNotes, test.wantSharedNotes) {
		t.Errorf("got shared notes %v, want %v", got.Matches[0].SharedNotes, test.wantSharedNotes)
	}
}

func assertEmptyName(t *testing.T, got Result, want string) {
	t.Helper()
	if want == "" {
		return
	}
	emptyName := ""
	if got.EmptyMatch != nil {
		emptyName = got.EmptyMatch.Name
	} else if len(got.EmptyMatches) > 0 {
		emptyName = got.EmptyMatches[0].Perfume.Name
	}
	if emptyName != want {
		t.Errorf("got empty perfume %q, want %q", emptyName, want)
	}
}

func TestCheckReturnsAtMostThreeBestMatches(t *testing.T) {
	candidate := draft(
		"Candidate",
		[]string{"Bergamotte", "Lavendel", "Zeder", "Moschus"},
		[]perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionGreenAromatic, perfume.DirectionWoody},
		[]perfume.Occasion{perfume.OccasionDaily},
	)
	collection := []perfume.Perfume{
		owned("One shared note", []string{"Bergamotte", "Rose", "Vanille", "Oud"}, []perfume.Direction{perfume.DirectionCitrusFresh}, []perfume.Occasion{perfume.OccasionDaily}),
		owned("Identical", []string{"Bergamotte", "Lavendel", "Zeder", "Moschus"}, []perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionGreenAromatic, perfume.DirectionWoody}, []perfume.Occasion{perfume.OccasionDaily}),
		owned("Three shared notes", []string{"Bergamotte", "Lavendel", "Zeder", "Rose"}, []perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionGreenAromatic}, []perfume.Occasion{perfume.OccasionDaily}),
		owned("Two shared notes", []string{"Bergamotte", "Lavendel", "Rose", "Oud"}, []perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionGreenAromatic}, []perfume.Occasion{perfume.OccasionDaily}),
	}

	got := Check(collection, candidate, "")
	if len(got.Matches) != 3 {
		t.Fatalf("got %d matches, want 3", len(got.Matches))
	}
	wantNames := []string{"Identical", "Three shared notes", "Two shared notes"}
	for index, want := range wantNames {
		if got.Matches[index].Perfume.Name != want {
			t.Errorf("got match %d %q, want %q", index, got.Matches[index].Perfume.Name, want)
		}
	}
	if got.Matches[0].Score != 100 {
		t.Errorf("got identical score %d, want 100", got.Matches[0].Score)
	}
}

func owned(name string, notes []string, directions []perfume.Direction, occasions []perfume.Occasion) perfume.Perfume {
	item := perfume.Perfume{Name: name, Brand: "Marke", FillLevel: perfume.FillLevelFull, Notes: makeNotes(notes)}
	for _, direction := range directions {
		item.Tags = append(item.Tags, perfume.Tag{Kind: perfume.TagKindDirection, Value: string(direction)})
	}
	for _, occasion := range occasions {
		item.Tags = append(item.Tags, perfume.Tag{Kind: perfume.TagKindOccasion, Value: string(occasion)})
	}
	return item
}

func draft(name string, notes []string, directions []perfume.Direction, occasions []perfume.Occasion) perfume.Draft {
	return perfume.Draft{Name: name, Brand: "Marke", Notes: makeNotes(notes), Directions: directions, Occasions: occasions}
}

func makeNotes(names []string) []perfume.Note {
	notes := make([]perfume.Note, 0, len(names))
	for _, name := range names {
		notes = append(notes, perfume.Note{Layer: perfume.LayerUnsorted, Name: name})
	}
	return notes
}
