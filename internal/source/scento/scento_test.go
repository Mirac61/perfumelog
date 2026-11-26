package scento_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"perfumelog/internal/source/scento"
	"slices"
	"testing"
)

func fakeScento(t *testing.T) *scento.Client {
	t.Helper()
	files := map[string]string{
		"/search":                          "testdata/search.json",
		"/perfumes/testwald-haus-beispiel": "testdata/details.json",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, known := files[r.URL.Path]
		if !known {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		http.ServeFile(w, r, file)
	}))
	t.Cleanup(server.Close)
	return scento.New(server.URL)
}

func TestSearchTakesTheReferenceOnlyFromAPerfumePage(t *testing.T) {
	candidates, err := fakeScento(t).Search(t.Context(), "testwald")
	if err != nil {
		t.Fatalf("search: %v", err)
	}

	cases := []struct {
		name      string
		reference string
	}{
		{name: "Testwald", reference: "testwald-haus-beispiel"},
		{name: "Nur Marke"},
		{name: "Boese Adresse"},
	}
	if len(candidates) != len(cases) {
		t.Fatalf("got %d candidates, want %d", len(candidates), len(cases))
	}
	for i, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := candidates[i]
			if got.Name != testCase.name || got.Brand != "Haus Beispiel" || got.Source != perfume.SourceScento {
				t.Errorf("got %+v", got)
			}
			if got.Reference != testCase.reference {
				t.Errorf("got reference %q, want %q", got.Reference, testCase.reference)
			}
		})
	}
}

func TestDetailsFillTheDraft(t *testing.T) {
	draft, err := fakeScento(t).Details(t.Context(), "testwald-haus-beispiel")
	if err != nil {
		t.Fatalf("details: %v", err)
	}

	if draft.Name != "Testwald" || draft.Brand != "Haus Beispiel" || draft.ReleaseYear != 2019 || draft.Concentration != perfume.ConcentrationEDP {
		t.Errorf("got %+v", draft)
	}
	wantNotes := []perfume.Note{
		{Layer: perfume.LayerTop, Name: "Apple"},
		{Layer: perfume.LayerHeart, Name: "Lavender"},
		{Layer: perfume.LayerHeart, Name: "Violet"},
		{Layer: perfume.LayerBase, Name: "Patchouli"},
	}
	if !slices.Equal(draft.Notes, wantNotes) {
		t.Errorf("got notes %v, want %v", draft.Notes, wantNotes)
	}
	wantDirections := []perfume.Direction{perfume.DirectionSweetGourmand, perfume.DirectionCitrusFresh, perfume.DirectionGreenAromatic}
	if !slices.Equal(draft.Directions, wantDirections) {
		t.Errorf("got directions %v, want %v", draft.Directions, wantDirections)
	}
	if want := []perfume.Season{perfume.SeasonSpring, perfume.SeasonAutumn}; !slices.Equal(draft.Seasons, want) {
		t.Errorf("got seasons %v, want %v", draft.Seasons, want)
	}
	if want := perfume.Daytimes(); !slices.Equal(draft.Daytimes, want) {
		t.Errorf("got daytimes %v, want %v", draft.Daytimes, want)
	}
	if draft.ListedSillage != nil || draft.ListedLongevity != nil {
		t.Errorf("got scales, want none: Scento has no sillage or longevity")
	}
}

func TestDetailsErrors(t *testing.T) {
	cases := []struct {
		name      string
		reference string
	}{
		{name: "unknown perfume", reference: "gibt-es-nicht"},
		{name: "no reference", reference: ""},
		{name: "path in reference", reference: "../search"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := fakeScento(t).Details(t.Context(), testCase.reference); !errors.Is(err, source.ErrNoDetails) {
				t.Errorf("got error %v, want ErrNoDetails", err)
			}
		})
	}
}
