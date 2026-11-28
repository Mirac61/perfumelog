package web

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"perfumelog/internal/source/fragella"
	"perfumelog/internal/source/scento"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
)

const scentoHits = `{"detail":{"matches":[
	{"name":"Scentoduft","house":"Haus Beispiel","family":"Green Leaf","page":"https://www.scento.com/perfumes/scentoduft"},
	{"name":"Ohnedetails","house":"Haus Beispiel","page":"https://www.scento.com/brand/haus-beispiel"}]}}`

const scentoHitsWithMore = `{"detail":{"matches":[
	{"name":"Scentoduft","house":"Haus Beispiel","page":"https://www.scento.com/perfumes/scentoduft"}]},"continuation":"next"}`

const scentoSecondPart = `{"detail":{"matches":[
	{"name":"Spaeterduft","house":"Haus Beispiel","page":"https://www.scento.com/perfumes/spaeterduft"}]}}`

const scentoOnlyWithoutDetails = `{"detail":{"matches":[
	{"name":"Ohnedetails","house":"Haus Beispiel","page":"https://www.scento.com/brand/haus-beispiel"}]}}`

const scentoDetails = `{"detail":{"name":"Scentoduft","house":"Haus Beispiel","year":2020,"pyramid":{"top":["Zeder"]},"character_words":["woody"],"wears":{"seasons":["summer"],"hours":["day"]}}}`

type fakeSources struct {
	fragellaStatus   int
	fragellaBody     string
	scentoDown       bool
	scentoBody       string
	laterParts       map[string]string // answer per continuation, a missing one fails
	searches         atomic.Int32
	scentoSearches   atomic.Int32
	scentoDetails    atomic.Int32
	fragellaSearches atomic.Int32
}

func (f *fakeSources) serveScento(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/search" {
		f.scentoSearches.Add(1)
	}
	if f.scentoDown {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	if r.URL.Path != "/search" {
		f.scentoDetails.Add(1)
		_, _ = w.Write([]byte(scentoDetails))
		return
	}
	f.searches.Add(1)
	body := f.scentoBody
	if continuation := r.URL.Query().Get("continuation"); continuation != "" {
		later, known := f.laterParts[continuation]
		if !known {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		body = later
	}
	_, _ = w.Write([]byte(body))
}

func (f *fakeSources) serveFragella(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/usage" {
		_, _ = w.Write([]byte(`{"usage":{"requests_remaining":17}}`))
		return
	}
	f.searches.Add(1)
	f.fragellaSearches.Add(1)
	w.WriteHeader(f.fragellaStatus)
	_, _ = w.Write([]byte(f.fragellaBody))
}

func (f *fakeSources) connect(t *testing.T, server *Server, withFragellaKey bool, options fragella.Options) {
	t.Helper()
	scentoServer := httptest.NewServer(http.HandlerFunc(f.serveScento))
	t.Cleanup(scentoServer.Close)

	var client *fragella.Client
	if withFragellaKey {
		fragellaServer := httptest.NewServer(http.HandlerFunc(f.serveFragella))
		t.Cleanup(fragellaServer.Close)
		options.BaseURL = fragellaServer.URL
		client = fragella.New("test-key", options)
	}
	server.lookup = newLookup(client, scento.New(scentoServer.URL))
}

func newFakeSources() *fakeSources {
	return &fakeSources{
		fragellaStatus: http.StatusOK,
		fragellaBody:   `[{"_id":"fragelladuft","Name":"Fragelladuft","Brand":"Haus Beispiel","Sillage":"Strong"}]`,
		scentoBody:     scentoHits,
	}
}

func TestLookupSituations(t *testing.T) {
	cases := []struct {
		name     string
		hasKey   bool
		change   func(*fakeSources)
		form     url.Values
		want     []string
		unwanted []string
	}{
		{
			name: "without key Scento answers and nobody mentions Fragella",
			form: url.Values{"q": {"duft"}},
			want: []string{
				"Scentoduft", "Ohnedetails", "2 Treffer · 1 mit Noten", "von Scento", "Wie von Scento", "nur mit Noten",
				"Haus Beispiel · Green Leaf", "Haus Beispiel · nur Name und Marke", "Selbst eintragen",
			},
			unwanted: []string{"Fragella", "Suchen diesen Monat", "es gibt noch mehr", "Nicht alle Treffer"},
		},
		{
			name: "with key Fragella answers and shows what is left", hasKey: true,
			form:     url.Values{"q": {"duft"}},
			want:     []string{"Fragelladuft", "noch 17 Suchen diesen Monat", "Bei Scento suchen", "1 Treffer", "von Fragella", "Wie von Fragella"},
			unwanted: []string{"Scentoduft", "höchstens 10 Treffer"},
		},
		{
			name: "user switches to Scento", hasKey: true,
			form: url.Values{"q": {"duft"}, "source": {"scento"}},
			want: []string{"Scentoduft"}, unwanted: []string{"Fragelladuft"},
		},
		{
			name: "quota used up", hasKey: true,
			change: func(f *fakeSources) { f.fragellaStatus = http.StatusTooManyRequests },
			form:   url.Values{"q": {"duft"}},
			want:   []string{"Fragella-Kontingent ist leer", "Scentoduft"},
		},
		{
			name: "Fragella is down", hasKey: true,
			change: func(f *fakeSources) { f.fragellaStatus = http.StatusInternalServerError },
			form:   url.Values{"q": {"duft"}},
			want:   []string{"Fragella ist gerade nicht erreichbar", "Scentoduft"},
		},
		{
			name:   "everything is down",
			change: func(f *fakeSources) { f.scentoDown = true },
			form:   url.Values{"q": {"duft"}},
			want:   []string{"Scento ist gerade nicht erreichbar", "selbst ein"},
		},
		{
			name:   "no hits",
			change: func(f *fakeSources) { f.scentoBody = `{"detail":{"matches":[]}}` },
			form:   url.Values{"q": {"duft"}},
			want:   []string{"Keine Treffer"},
		},
		{
			name: "cap reached",
			change: func(sources *fakeSources) {
				sources.scentoBody = scentoHitsWithMore
				sources.laterParts = map[string]string{"next": scentoHitsWithMore}
			},
			form: url.Values{"q": {"duft"}},
			want: []string{"Die ersten 5 Treffer, es gibt noch mehr. Such genauer."},
		},
		{
			name:   "later part fails",
			change: func(f *fakeSources) { f.scentoBody = scentoHitsWithMore },
			form:   url.Values{"q": {"duft"}},
			want:   []string{"Scentoduft", "Nicht alle Treffer ließen sich laden. Such noch einmal."},
		},
		{
			name: "Fragella may have more", hasKey: true,
			change: func(sources *fakeSources) {
				hit := `{"Name":"Fragelladuft","Brand":"Haus Beispiel"}`
				sources.fragellaBody = "[" + strings.Repeat(hit+",", 9) + hit + "]"
			},
			form: url.Values{"q": {"duft"}},
			want: []string{"Fragella zeigt höchstens 10 Treffer, es kann mehr geben. Such genauer oder bei Scento."},
		},
		{
			name: "too short",
			form: url.Values{"q": {"du"}},
			want: []string{"mindestens 3 Zeichen"}, unwanted: []string{"Scentoduft", "Keine Treffer"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := newTestServer(t)
			cookie := signUp(t, server)
			sources := newFakeSources()
			if testCase.change != nil {
				testCase.change(sources)
			}
			sources.connect(t, server, testCase.hasKey, fragella.Options{})

			page := searchPage(t, server, cookie, testCase.form)

			assertPage(t, page, testCase.want, testCase.unwanted)
		})
	}
}

// searchPage sends a search and follows the redirect to the result page.
func searchPage(t *testing.T, server *Server, cookie *http.Cookie, form url.Values) string {
	t.Helper()
	response := postAs(t, server, "/perfumes/lookup", form, cookie)
	if response.Code == http.StatusSeeOther {
		response = getAs(t, server, response.Header().Get("Location"), cookie)
	}
	if response.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
	}
	return response.Body.String()
}

// searchAddress searches for "duft" and returns where the result page is.
func searchAddress(t *testing.T, server *Server, cookie *http.Cookie) string {
	t.Helper()
	response := postAs(t, server, "/perfumes/lookup", url.Values{"q": {"duft"}}, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	return response.Header().Get("Location")
}

// searchLinks returns the addresses of the sort links and the filter switch.
func searchLinks(t *testing.T, page string) []string {
	t.Helper()
	var links []string
	for _, match := range regexp.MustCompile(`href="(/perfumes/search\?[^"]+)"`).FindAllStringSubmatch(page, -1) {
		links = append(links, html.UnescapeString(match[1]))
	}
	if len(links) != 4 {
		t.Fatalf("got search links %v, want three orders and one switch", links)
	}
	return links
}

// resultLink returns the address of the hit with this name.
func resultLink(t *testing.T, page, name string) string {
	t.Helper()
	pattern := regexp.MustCompile(`href="(/perfumes/new\?result=[^"]+)"[^>]*>(?s:.*?)</a>`)
	for _, match := range pattern.FindAllStringSubmatch(page, -1) {
		if strings.Contains(match[0], name) {
			return match[1]
		}
	}
	t.Fatalf("got no result link for %s", name)
	return ""
}

func TestChoosingAHitPrefillsTheForm(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})
	results := searchPage(t, server, cookie, url.Values{"q": {"duft"}})

	cases := []struct {
		name string
		hit  string
		want []string
	}{
		{name: "with details", hit: "Scentoduft", want: []string{`value="Scentoduft"`, `value="2020"`, `value="Zeder"`, `name="source" value="scento"`, `name="source_reference" value="scentoduft"`}},
		{name: "without details", hit: "Ohnedetails", want: []string{`value="Ohnedetails"`, `value="Haus Beispiel"`, "keine Details"}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := getAs(t, server, resultLink(t, results, testCase.hit), cookie)
			assertPage(t, response.Body.String(), testCase.want, nil)
		})
	}

	t.Run("expired or made up result", func(t *testing.T) {
		response := getAs(t, server, "/perfumes/new?result=999-0", cookie)
		assertPage(t, response.Body.String(), []string{"Such noch einmal"}, nil)
	})

	t.Run("hit of another account", func(t *testing.T) {
		stranger := addSecondAccount(t, server)
		response := getAs(t, server, resultLink(t, results, "Scentoduft"), stranger)
		assertPage(t, response.Body.String(), []string{"Such noch einmal"}, []string{`value="Scentoduft"`})
	})
}

func TestLookupWarnsAboutAnOwnedPerfume(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})
	createPerfume(t, server, cookie, url.Values{"name": {"scentoduft"}, "brand": {"HAUS BEISPIEL"}})

	results := searchPage(t, server, cookie, url.Values{"q": {"duft"}})
	assertPage(t, results, []string{"Schon in deiner Sammlung"}, nil)

	form := getAs(t, server, resultLink(t, results, "Scentoduft"), cookie).Body.String()
	assertPage(t, form, []string{"Dieses Parfüm hast du schon"}, nil)
}

func TestTheSameSearchIsSentOnce(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	sources := newFakeSources()
	sources.connect(t, server, true, fragella.Options{})

	for _, query := range []string{"duft", " DUFT "} {
		postAs(t, server, "/perfumes/lookup", url.Values{"q": {query}}, cookie)
	}

	if got := sources.searches.Load(); got != 1 {
		t.Errorf("got %d requests, want 1", got)
	}
}

func TestLookupRedirectsOnlyWithAList(t *testing.T) {
	cases := []struct {
		name   string
		change func(*fakeSources)
		query  string
		want   int
	}{
		{name: "hits", query: "duft", want: http.StatusSeeOther},
		{name: "empty list", query: "duft", change: func(f *fakeSources) { f.scentoBody = `{"detail":{"matches":[]}}` }, want: http.StatusSeeOther},
		{name: "too short", query: "du", want: http.StatusOK},
		{name: "source down", query: "duft", change: func(f *fakeSources) { f.scentoDown = true }, want: http.StatusOK},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := newTestServer(t)
			cookie := signUp(t, server)
			sources := newFakeSources()
			if testCase.change != nil {
				testCase.change(sources)
			}
			sources.connect(t, server, false, fragella.Options{})

			response := postAs(t, server, "/perfumes/lookup", url.Values{"q": {testCase.query}}, cookie)

			if response.Code != testCase.want {
				t.Errorf("got status %d, want %d", response.Code, testCase.want)
			}
		})
	}
}

func TestSearchFieldWithoutSearch(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})

	for _, path := range []string{"/perfumes/new", "/perfumes/search"} {
		t.Run(path, func(t *testing.T) {
			response := getAs(t, server, path, cookie)

			if response.Code != http.StatusOK {
				t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
			}
			assertPage(t, response.Body.String(), []string{`action="/perfumes/lookup"`}, []string{"Keine Treffer", "Such noch einmal"})
		})
	}
}

func TestSortingKeepsTheRightHit(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})
	sorted := getAs(t, server, searchAddress(t, server, cookie)+"&sort=name", cookie).Body.String()

	if strings.Index(sorted, "Ohnedetails") > strings.Index(sorted, "Scentoduft") {
		t.Fatalf("got Scentoduft first, want the hits sorted by name")
	}
	form := getAs(t, server, resultLink(t, sorted, "Ohnedetails"), cookie).Body.String()
	assertPage(t, form, []string{`value="Ohnedetails"`}, []string{`value="Scentoduft"`})
}

func TestSortingCostsNoRequest(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	sources := newFakeSources()
	sources.connect(t, server, false, fragella.Options{})
	address := searchAddress(t, server, cookie)

	for _, choice := range []string{"&sort=name", "&sort=brand", "&details=1"} {
		page := getAs(t, server, address+choice, cookie).Body.String()
		assertPage(t, page, []string{"Scentoduft"}, nil)
	}

	if got := sources.searches.Load(); got != 1 {
		t.Errorf("got %d requests, want 1", got)
	}
}

func TestFailedPartIsAskedAgain(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	sources := newFakeSources()
	sources.scentoBody = scentoHitsWithMore
	sources.connect(t, server, false, fragella.Options{})
	first := searchPage(t, server, cookie, url.Values{"q": {"duft"}})
	assertPage(t, first, []string{"Scentoduft", "Nicht alle Treffer"}, []string{"Spaeterduft"})

	sources.laterParts = map[string]string{"next": scentoSecondPart}
	second := searchPage(t, server, cookie, url.Values{"q": {"duft"}})
	assertPage(t, second, []string{"Scentoduft", "Spaeterduft"}, []string{"Nicht alle Treffer"})

	complete := sources.searches.Load()
	searchPage(t, server, cookie, url.Values{"q": {"duft"}})
	if got := sources.searches.Load(); got != complete {
		t.Errorf("got %d requests, want %d: the complete search is kept", got, complete)
	}
}

func TestFallbackNoticeSurvivesSorting(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	sources := newFakeSources()
	sources.fragellaStatus = http.StatusTooManyRequests
	sources.connect(t, server, true, fragella.Options{})
	address := searchAddress(t, server, cookie)
	results := getAs(t, server, address, cookie).Body.String()

	for _, link := range append(searchLinks(t, results), address) {
		t.Run(link, func(t *testing.T) {
			page := getAs(t, server, link, cookie).Body.String()
			assertPage(t, page, []string{"Fragella-Kontingent ist leer", "Scentoduft"}, nil)
		})
	}

	t.Run("unknown value", func(t *testing.T) {
		page := getAs(t, server, strings.Replace(address, "fallback=quota", "fallback=erfunden", 1), cookie).Body.String()
		assertPage(t, page, []string{"Scentoduft"}, []string{"Kontingent ist leer", "erfunden"})
	})
}

func TestSearchKeepsSpecialCharacters(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})
	want := []string{"Scentoduft", `value="L&#39;Air &amp; Eau #5"`}

	results := searchPage(t, server, cookie, url.Values{"q": {"L'Air & Eau #5"}})
	assertPage(t, results, want, nil)

	for _, link := range searchLinks(t, results) {
		page := getAs(t, server, link, cookie).Body.String()
		assertPage(t, page, want, []string{"Such noch einmal"})
	}
}

func TestSearchPageRefusesOtherSearches(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})
	address := searchAddress(t, server, cookie)
	stranger := addSecondAccount(t, server)

	cases := []struct {
		name    string
		address string
		cookie  *http.Cookie
		query   string
	}{
		{name: "made up number", address: "/perfumes/search?search=999&q=duft", cookie: cookie, query: "duft"},
		{name: "no number", address: "/perfumes/search?search=x&q=duft", cookie: cookie, query: "duft"},
		{name: "other query", address: strings.Replace(address, "q=duft", "q=anderes", 1), cookie: cookie, query: "anderes"},
		{name: "other account", address: address, cookie: stranger, query: "duft"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			page := getAs(t, server, testCase.address, testCase.cookie).Body.String()

			assertPage(t, page, []string{"Such noch einmal", `value="` + testCase.query + `"`}, []string{"Scentoduft", "Keine Treffer"})
		})
	}
}

func TestFilterWithoutHits(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	sources := newFakeSources()
	sources.scentoBody = scentoOnlyWithoutDetails
	sources.connect(t, server, false, fragella.Options{})

	page := getAs(t, server, searchAddress(t, server, cookie)+"&details=1", cookie).Body.String()

	assertPage(t, page,
		[]string{"1 Treffer · 0 mit Noten", "Keiner dieser Treffer hat Noten.", "Alle zeigen"},
		[]string{"Keine Treffer", "Ohnedetails"})
}

func TestLookupIsLimitedPerAccount(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	newFakeSources().connect(t, server, false, fragella.Options{})
	handler := server.routes()

	var last int
	for range 11 {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/perfumes/lookup", strings.NewReader("q=duft"))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.AddCookie(cookie)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		last = recorder.Code
	}

	if last != http.StatusTooManyRequests {
		t.Errorf("got status %d for the 11th search, want %d", last, http.StatusTooManyRequests)
	}
}
