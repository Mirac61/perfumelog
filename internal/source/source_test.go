package source_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"slices"
	"strings"
	"testing"
)

func TestGetJSONRefusesBrokenAnswers(t *testing.T) {
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"name":"foreign"}`))
	}))
	defer elsewhere.Close()
	foreignURL := strings.Replace(elsewhere.URL, "127.0.0.1", "localhost", 1)

	cases := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{name: "server error", handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }},
		{name: "not JSON", handler: func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) }},
		{name: "more than 1 MB", handler: func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"name":"` + strings.Repeat("a", 1<<20) + `"}`))
		}},
		{name: "redirect to another host", handler: func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, foreignURL, http.StatusFound)
		}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(testCase.handler)
			defer server.Close()

			var answer struct{ Name string }
			err := source.GetJSON(t.Context(), source.NewHTTPClient(), server.URL, nil, &answer)
			if !errors.Is(err, source.ErrUnavailable) {
				t.Errorf("got error %v, want ErrUnavailable", err)
			}
		})
	}
}

func TestDirectionsFromWords(t *testing.T) {
	cases := []struct {
		name  string
		words []string
		want  []perfume.Direction
	}{
		{name: "known words in any case", words: []string{"Woody", "OUD"}, want: []perfume.Direction{perfume.DirectionWoody, perfume.DirectionOud}},
		{name: "two word accent", words: []string{"fresh spicy"}, want: []perfume.Direction{perfume.DirectionSpicy}},
		{name: "order follows the words", words: []string{"sweet", "citrus"}, want: []perfume.Direction{perfume.DirectionSweetGourmand, perfume.DirectionCitrusFresh}},
		{name: "unknown words are ignored", words: []string{"warm", "metallic"}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := source.Directions(testCase.words); !slices.Equal(got, testCase.want) {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestForeignTextIsCutAndCleaned(t *testing.T) {
	if got := source.Text("  " + strings.Repeat("ä", 500) + "  "); len([]rune(got)) != source.MaxTextLength {
		t.Errorf("got %d characters, want %d", len([]rune(got)), source.MaxTextLength)
	}
	notes := source.Notes(perfume.LayerTop, append([]string{" Rose, wild ", ""}, slices.Repeat([]string{"x"}, 100)...))
	if len(notes) != source.MaxNotesPerLayer {
		t.Errorf("got %d notes, want %d", len(notes), source.MaxNotesPerLayer)
	}
	// The form separates notes with commas.
	if notes[0].Name != "Rose wild" {
		t.Errorf("got note %q, want %q", notes[0].Name, "Rose wild")
	}
}
