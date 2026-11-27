package web

import (
	"net/url"
	"strings"
	"testing"
)

func TestWhatDoIWear(t *testing.T) {
	cases := []struct {
		name     string
		perfumes []url.Values
		path     string
		want     []string
		unwanted []string
	}{
		{
			name: "empty collection invites the first entry",
			path: "/",
			want: []string{"Erstes Parfüm anlegen"}, unwanted: []string{`name="occasion"`},
		},
		{
			name:     "starts with the all-rounder",
			perfumes: []url.Values{{"name": {"Dateduft"}, "brand": {"M"}, "occasions": {"date"}}},
			path:     "/",
			want:     []string{"Dateduft", "Allrounder", "Tag oder Abend", "Anlass wählen", `aria-current="true"`},
			unwanted: []string{"Tipp auf einen Anlass"},
		},
		{
			name: "suggestion with scent trail and reasons",
			perfumes: []url.Values{{
				"name": {"Dateduft"}, "brand": {"M"}, "occasions": {"date"}, "notes_top": {"Bergamotte"}, "own_longevity": {"4"},
			}},
			path: "/?occasion=date&season=summer",
			want: []string{"Dateduft", "Bergamotte", "Duftverlauf zeigen", "Passt: Date, hält lang", `href="/perfumes/1"`},
		},
		{
			name:     "nothing fits",
			perfumes: []url.Values{{"name": {"Dateduft"}, "brand": {"M"}, "occasions": {"date"}}},
			path:     "/?occasion=sport&season=summer",
			want:     []string{"Keins deiner Parfüms passt"}, unwanted: []string{"Dateduft"},
		},
		{
			name:     "only empty bottles in all-rounder",
			perfumes: []url.Values{{"name": {"Leerduft"}, "brand": {"M"}, "fill_level": {"empty"}}},
			path:     "/",
			want:     []string{"Alle deine Flaschen sind leer."},
			unwanted: []string{"Leerduft", "Passt:"},
		},
		{
			name:     "all-rounder suggestion without reasons hides Passt line",
			perfumes: []url.Values{{"name": {"Purduft"}, "brand": {"M"}}},
			path:     "/?season=summer",
			want:     []string{"Purduft"},
			unwanted: []string{"Passt:"},
		},
		{
			name:     "wanted direction is missing",
			perfumes: []url.Values{{"name": {"Dateduft"}, "brand": {"M"}, "occasions": {"date"}}},
			path:     "/?occasion=date&direction=woody&season=summer",
			want:     []string{"Kein Parfüm in deiner Sammlung ist „holzig“", "Dateduft"},
		},
		{
			name:     "unknown values fall back to the all-rounder",
			perfumes: []url.Values{{"name": {"Dateduft"}, "brand": {"M"}, "occasions": {"date"}}},
			path:     "/?occasion=nap&season=monsoon",
			want:     []string{"Dateduft", "Allrounder", `aria-current="true"`},
			unwanted: []string{"Tipp auf einen Anlass"},
		},
		{
			name: "more than three matches offers shuffle link",
			perfumes: []url.Values{
				{"name": {"Eins"}, "brand": {"M"}, "occasions": {"date"}},
				{"name": {"Zwei"}, "brand": {"M"}, "occasions": {"date"}},
				{"name": {"Drei"}, "brand": {"M"}, "occasions": {"date"}},
				{"name": {"Vier"}, "brand": {"M"}, "occasions": {"date"}},
			},
			path: "/?occasion=date&season=summer",
			want: []string{"Andere mischen", "shuffle=1"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := newTestServer(t)
			cookie := signUp(t, server)
			for _, form := range testCase.perfumes {
				createPerfume(t, server, cookie, form)
			}

			page := getAs(t, server, testCase.path, cookie).Body.String()

			unwanted := append([]string{`name="season"`, "Vorschläge aktualisieren"}, testCase.unwanted...)
			assertPage(t, page, testCase.want, unwanted)
		})
	}
}

func TestNavigationMarksTheCurrentPage(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	cases := map[string]string{
		"/":             "/",
		"/collection":   "/collection",
		"/layering":     "/layering",
		"/perfumes/new": "/perfumes/new",
	}
	for path, current := range cases {
		t.Run(path, func(t *testing.T) {
			page := getAs(t, server, path, cookie).Body.String()
			if got := strings.Count(page, `aria-current="page"`); got != 1 {
				t.Fatalf("got %d current entries, want 1", got)
			}
			if !strings.Contains(page, `<a href="`+current+`" aria-current="page"`) {
				t.Errorf("got the wrong entry marked, want %s", current)
			}
		})
	}
}

func TestNavigationOffersLogoutOnWideScreens(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	page := getAs(t, server, "/", cookie).Body.String()

	navigation, _, _ := strings.Cut(page, "</nav>")
	assertPage(t, navigation, []string{"PerfumeLog</p>", `action="/logout"`, "Abmelden"}, nil)
}

func TestHomeOffersCombos(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	perfumeOne := createPerfume(t, server, cookie, url.Values{"name": {"Wood A"}, "brand": {"Brand"}})
	perfumeTwo := createPerfume(t, server, cookie, url.Values{"name": {"Citrus B"}, "brand": {"Brand"}})

	firstID := strings.TrimPrefix(perfumeOne, "/perfumes/")
	secondID := strings.TrimPrefix(perfumeTwo, "/perfumes/")

	postAs(t, server, "/layering", url.Values{
		"first_perfume_id":  {firstID},
		"second_perfume_id": {secondID},
		"rating":            {"5"},
		"note":              {"Super Kombi"},
	}, cookie)

	page := getAs(t, server, "/", cookie).Body.String()
	assertPage(t, page, []string{"Als Kombi", "Wood A", "Citrus B", "Super Kombi"}, nil)
}
