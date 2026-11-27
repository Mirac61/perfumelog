package scento_test

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"perfumelog/internal/source/scento"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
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
	results, err := fakeScento(t).Search(t.Context(), "testwald")
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	candidates := results.Hits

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

	if got := results.Hits[0].Family; got != "Wood & Root" {
		t.Errorf("got family %q, want %q", got, "Wood & Root")
	}
}

type fakePart func(w http.ResponseWriter, r *http.Request, number int)

func sendPart(w http.ResponseWriter, number int, continuation string) {
	next := "null"
	if continuation != "" {
		next = `"` + continuation + `"`
	}
	_, _ = fmt.Fprintf(w, `{"detail":{"matches":[{"name":"Duft %d"}]},"continuation":%s}`, number, next)
}

func twoParts(w http.ResponseWriter, r *http.Request, number int) {
	if r.URL.Query().Get("continuation") == "next-1" {
		sendPart(w, number, "")
		return
	}
	sendPart(w, number, "next-1")
}

func endlessParts(w http.ResponseWriter, _ *http.Request, number int) {
	sendPart(w, number, fmt.Sprintf("next-%d", number))
}

func secondPartFails(w http.ResponseWriter, _ *http.Request, number int) {
	if number == 1 {
		sendPart(w, number, "next-1")
		return
	}
	w.WriteHeader(http.StatusBadGateway)
}

func secondPartHangs(w http.ResponseWriter, r *http.Request, number int) {
	if number == 1 {
		sendPart(w, number, "next-1")
		return
	}
	<-r.Context().Done()
}

func longContinuation(w http.ResponseWriter, _ *http.Request, number int) {
	sendPart(w, number, strings.Repeat("a", 201))
}

func firstPartFails(w http.ResponseWriter, _ *http.Request, _ int) {
	w.WriteHeader(http.StatusBadGateway)
}

func scentoInParts(t *testing.T, part fakePart, requests *atomic.Int32) *scento.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		number := requests.Add(1)
		if r.URL.Query().Get("q") != "duft" || r.URL.Query().Get("kind") != "perfume" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		part(w, r, int(number))
	}))
	t.Cleanup(server.Close)
	return scento.New(server.URL)
}

func TestSearchLoadsFollowingParts(t *testing.T) {
	cases := []struct {
		name         string
		part         fakePart
		timeout      time.Duration
		wantHits     int
		wantRest     source.Rest
		wantRequests int32
		wantErr      error
	}{
		{name: "two parts", part: twoParts, wantHits: 2, wantRest: source.RestNone, wantRequests: 2},
		{name: "stops after five parts", part: endlessParts, wantHits: 5, wantRest: source.RestBeyondLimit, wantRequests: 5},
		{name: "later part fails", part: secondPartFails, wantHits: 1, wantRest: source.RestFailed, wantRequests: 2},
		{name: "later part is too slow", part: secondPartHangs, timeout: 200 * time.Millisecond, wantHits: 1, wantRest: source.RestFailed, wantRequests: 2},
		{name: "continuation too long", part: longContinuation, wantHits: 1, wantRest: source.RestFailed, wantRequests: 1},
		{name: "first part fails", part: firstPartFails, wantRequests: 1, wantErr: source.ErrUnavailable},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), cmp.Or(testCase.timeout, time.Minute))
			defer cancel()
			var requests atomic.Int32
			results, err := scentoInParts(t, testCase.part, &requests).Search(ctx, "duft")

			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("got error %v, want %v", err, testCase.wantErr)
			}
			if got := len(results.Hits); got != testCase.wantHits {
				t.Errorf("got %d hits, want %d", got, testCase.wantHits)
			}
			if results.Rest != testCase.wantRest {
				t.Errorf("got rest %d, want %d", results.Rest, testCase.wantRest)
			}
			if got := requests.Load(); got != testCase.wantRequests {
				t.Errorf("got %d requests, want %d", got, testCase.wantRequests)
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
