package web

import (
	"html"
	"net/http"
	"net/url"
	"perfumelog/internal/source/fragella"
	"regexp"
	"strings"
	"testing"
)

func TestPurchaseSearchUsesScentoFirst(t *testing.T) {
	tests := []struct {
		name            string
		query           string
		hasKey          bool
		change          func(*fakeSources)
		want            []string
		unwanted        []string
		wantScentoCalls int32
	}{
		{
			name:            "exact Scento hit needs no Fragella fallback",
			query:           "Scentoduft",
			hasKey:          true,
			want:            []string{"Scentoduft", "Genauer Treffer", "von Scento"},
			unwanted:        []string{"Bei Fragella suchen", "Fragelladuft"},
			wantScentoCalls: 1,
		},
		{
			name:            "only similar Scento hits offer Fragella",
			query:           "duft",
			hasKey:          true,
			want:            []string{"Scentoduft", "Bei Fragella suchen", "noch 17 Suchen"},
			unwanted:        []string{"Fragelladuft"},
			wantScentoCalls: 1,
		},
		{
			name:            "exact hit without details still offers Fragella",
			query:           "Ohnedetails",
			hasKey:          true,
			want:            []string{"Ohnedetails", "Genauer Treffer", "Bei Fragella suchen"},
			wantScentoCalls: 1,
		},
		{
			name:            "Scento failure does not silently call Fragella",
			query:           "duft",
			hasKey:          true,
			change:          func(sources *fakeSources) { sources.scentoDown = true },
			want:            []string{"Scento ist gerade nicht erreichbar", "Bei Fragella suchen"},
			unwanted:        []string{"Fragelladuft"},
			wantScentoCalls: 1,
		},
		{
			name:            "without a key there is no Fragella action",
			query:           "duft",
			want:            []string{"Scentoduft", "von Scento"},
			unwanted:        []string{"Bei Fragella suchen", "noch 17 Suchen"},
			wantScentoCalls: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newTestServer(t)
			cookie := signUp(t, server)
			sources := newFakeSources()
			if test.change != nil {
				test.change(sources)
			}
			sources.connect(t, server, test.hasKey, fragella.Options{})

			page := purchaseSearchPage(t, server, cookie, url.Values{"q": {test.query}})
			assertPage(t, page, test.want, test.unwanted)
			if got := sources.scentoSearches.Load(); got != test.wantScentoCalls {
				t.Errorf("got %d Scento searches, want %d", got, test.wantScentoCalls)
			}
			if got := sources.fragellaSearches.Load(); got != 0 {
				t.Errorf("got %d Fragella searches, want 0", got)
			}
		})
	}
}

func TestPurchasePageDoesNotCallSources(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	sources := newFakeSources()
	sources.connect(t, server, true, fragella.Options{})

	response := getAs(t, server, "/purchase", cookie)
	assertPage(t, response.Body.String(), []string{"Kaufcheck", "Kostenlos bei Scento suchen", "Wofür willst du ihn tragen?", "Sport"}, []string{"Bei Fragella suchen", "Suchen diesen Monat"})
	if got := sources.searches.Load(); got != 0 {
		t.Errorf("got %d source searches, want 0", got)
	}
}

func TestPurchaseFragellaRequiresAnExplicitSearch(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	sources := newFakeSources()
	sources.connect(t, server, true, fragella.Options{})
	first := purchaseSearchPage(t, server, cookie, url.Values{"q": {"duft"}, "occasion": {"sport"}})
	assertPage(t, first, []string{"Bei Fragella suchen"}, nil)

	response := postAs(t, server, "/purchase/lookup", url.Values{"q": {"duft"}, "occasion": {"sport"}, "source": {"fragella"}}, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	results := getAs(t, server, response.Header().Get("Location"), cookie).Body.String()
	assertPage(t, results, []string{"Fragelladuft", "von Fragella"}, []string{"Scentoduft", "Bei Fragella suchen"})
	if got := sources.scentoSearches.Load(); got != 1 {
		t.Errorf("got %d Scento searches, want 1", got)
	}
	if got := sources.fragellaSearches.Load(); got != 1 {
		t.Errorf("got %d Fragella searches, want 1", got)
	}

	check := getAs(t, server, purchaseResultLink(t, results, "Fragelladuft"), cookie).Body.String()
	assertPage(t, check, []string{"Kauf ist eher sinnvoll", "Sport", "Fragelladuft"}, nil)
	if got := sources.fragellaSearches.Load(); got != 1 {
		t.Errorf("got %d Fragella searches after details, want 1", got)
	}
}

func TestPurchaseCheckComparesWithCollectionWithoutSaving(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	sources := newFakeSources()
	sources.connect(t, server, false, fragella.Options{})
	createPerfume(t, server, cookie, url.Values{
		"name": {"Alltagsduft"}, "brand": {"Haus Beispiel"}, "notes_top": {"Zeder"},
		"directions": {"woody"}, "occasions": {"daily"}, "seasons": {"summer"},
	})

	results := purchaseSearchPage(t, server, cookie, url.Values{"q": {"Scentoduft"}, "occasion": {"sport"}})
	check := getAs(t, server, purchaseResultLink(t, results, "Scentoduft"), cookie).Body.String()
	assertPage(t, check, []string{
		"Kauf ist eher sinnvoll", "Sport", "Alltagsduft", "Gemeinsame Noten: Zeder", "Gemeinsame Richtungen:", "bg-direction-woody",
	}, nil)
	if got := sources.scentoSearches.Load(); got != 1 {
		t.Errorf("got %d Scento searches, want 1", got)
	}
	if got := sources.scentoDetails.Load(); got != 1 {
		t.Errorf("got %d Scento detail requests, want 1", got)
	}

	collection := getAs(t, server, "/collection", cookie).Body.String()
	if strings.Contains(collection, ">Scentoduft<") {
		t.Error("got checked candidate in the collection, want no saved purchase candidate")
	}
}

func TestPurchaseCheckWithoutDetailsStaysUnclear(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})
	results := purchaseSearchPage(t, server, cookie, url.Values{"q": {"Ohnedetails"}})

	check := getAs(t, server, purchaseResultLink(t, results, "Ohnedetails"), cookie).Body.String()
	assertPage(t, check, []string{"Noch keine klare Einschätzung", "keine Duftdetails", "Ohnedetails"}, nil)
}

func TestPurchaseSuggestsReplacingAnEmptyBottle(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})
	createPerfume(t, server, cookie, url.Values{
		"name": {"Scentoduft"}, "brand": {"Haus Beispiel"}, "bottle_kind": {"bottle"}, "fill_level": {"empty"},
		"notes_top": {"Zeder"}, "directions": {"woody"}, "occasions": {"daily"},
	})

	results := purchaseSearchPage(t, server, cookie, url.Values{"q": {"Scentoduft"}})
	check := getAs(t, server, purchaseResultLink(t, results, "Scentoduft"), cookie).Body.String()
	assertPage(t, check, []string{"Nachkauf kann sich lohnen", "Flakon Scentoduft ist leer", "Leeren Eintrag ansehen"}, []string{"Kauf ist eher nicht nötig"})
}

func TestPurchaseResultBelongsToOneAccount(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})
	results := purchaseSearchPage(t, server, cookie, url.Values{"q": {"Scentoduft"}})
	stranger := addSecondAccount(t, server)

	response := getAs(t, server, purchaseResultLink(t, results, "Scentoduft"), stranger)
	assertPage(t, response.Body.String(), []string{"Treffer sind abgelaufen"}, []string{"<h1 class=\"font-heading text-4xl font-semibold tracking-tight wrap-anywhere\">Scentoduft</h1>"})
}

func purchaseSearchPage(t *testing.T, server *Server, cookie *http.Cookie, form url.Values) string {
	t.Helper()
	response := postAs(t, server, "/purchase/lookup", form, cookie)
	if response.Code == http.StatusSeeOther {
		response = getAs(t, server, response.Header().Get("Location"), cookie)
	}
	if response.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
	}
	return response.Body.String()
}

func purchaseResultLink(t *testing.T, page, name string) string {
	t.Helper()
	pattern := regexp.MustCompile(`href="(/purchase/check\?[^"]+)"[^>]*>(?s:.*?)</a>`)
	for _, match := range pattern.FindAllStringSubmatch(page, -1) {
		if strings.Contains(match[0], name) {
			return html.UnescapeString(match[1])
		}
	}
	t.Fatalf("got no purchase result link for %s", name)
	return ""
}
