package pages

import (
	"regexp"
	"strings"
	"testing"
)

func TestScalesAreSliders(t *testing.T) {
	html := render(t, PerfumeForm(PerfumeFormData{OwnSillage: "3", OwnLongevity: "4", Liking: "5"}))

	cases := []struct {
		field string
		value string
		word  string
	}{
		{field: "listed_sillage", value: "0", word: "noch offen"},
		{field: "own_sillage", value: "3", word: "mittel"},
		{field: "listed_longevity", value: "0", word: "noch offen"},
		{field: "own_longevity", value: "4", word: "lang, 8 bis 12 Stunden"},
		{field: "liking", value: "5", word: "5 von 5"},
	}

	for _, testCase := range cases {
		t.Run(testCase.field, func(t *testing.T) {
			sliders := regexp.MustCompile(`<input[^>]*name="`+testCase.field+`"[^>]*>`).FindAllString(html, -1)
			if len(sliders) != 1 {
				t.Fatalf("got %d inputs, want one slider", len(sliders))
			}

			for _, part := range []string{`type="range"`, `min="0"`, `max="5"`, `step="1"`, `value="` + testCase.value + `"`, `aria-valuetext="` + testCase.word + `"`, `data-level-words="noch offen|`} {
				if !strings.Contains(sliders[0], part) {
					t.Errorf("got %q, want %q on it", sliders[0], part)
				}
			}
			output := regexp.MustCompile(`<output[^>]*for="` + testCase.field + `"[^>]*>` + testCase.word + `</output>`)
			if !output.MatchString(html) {
				t.Errorf("got no output with %q, want the server to show the word already", testCase.word)
			}
		})
	}
}

func TestSliderNamesBothEnds(t *testing.T) {
	html := render(t, levelSlider("own_sillage", "Sillage, bei mir", "", []string{"noch offen", "hautnah", "leicht", "mittel", "stark", "raumfüllend"}))

	for _, part := range []string{`for="own_sillage"`, "Sillage, bei mir", ">hautnah</span>", ">raumfüllend</span>", `value="0"`} {
		if !strings.Contains(html, part) {
			t.Errorf("got %q, want %q in it", html, part)
		}
	}
}

func TestDetailAfterSavingOffersTheNextPerfume(t *testing.T) {
	cases := []struct {
		name      string
		justSaved bool
	}{
		{name: "just saved", justSaved: true},
		{name: "opened later"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			html := render(t, PerfumeDetail(PerfumeDetailData{JustSaved: testCase.justSaved}))
			if got := strings.Contains(html, "Nächstes hinzufügen"); got != testCase.justSaved {
				t.Errorf("got offer %v, want %v", got, testCase.justSaved)
			}
		})
	}
}
