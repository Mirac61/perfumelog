package web

import (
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
	{"name":"Scentoduft","house":"Haus Beispiel","page":"https://www.scento.com/perfumes/scentoduft"},
	{"name":"Ohnedetails","house":"Haus Beispiel","page":"https://www.scento.com/brand/haus-beispiel"}]}}`

const scentoDetails = `{"detail":{"name":"Scentoduft","house":"Haus Beispiel","year":2020,"pyramid":{"top":["Zeder"]}}}`

type fakeSources struct {
	fragellaStatus int
	fragellaBody   string
	scentoDown     bool
	scentoBody     string
	searches       atomic.Int32
}

func (f *fakeSources) serveScento(w http.ResponseWriter, r *http.Request) {
	if f.scentoDown {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	if r.URL.Path != "/search" {
		_, _ = w.Write([]byte(scentoDetails))
		return
	}
	f.searches.Add(1)
	_, _ = w.Write([]byte(f.scentoBody))
}

func (f *fakeSources) serveFragella(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/usage" {
		_, _ = w.Write([]byte(`{"usage":{"requests_remaining":17}}`))
		return
	}
	f.searches.Add(1)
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
			want: []string{"Scentoduft", "Ohnedetails", "Scento"}, unwanted: []string{"Fragella", "Suchen diesen Monat"},
		},
		{
			name: "with key Fragella answers and shows what is left", hasKey: true,
			form: url.Values{"q": {"duft"}},
			want: []string{"Fragelladuft", "noch 17 Suchen diesen Monat"}, unwanted: []string{"Scentoduft"},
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

			response := postAs(t, server, "/perfumes/lookup", testCase.form, cookie)

			if response.Code != http.StatusOK {
				t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
			}
			assertPage(t, response.Body.String(), testCase.want, testCase.unwanted)
		})
	}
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
	results := postAs(t, server, "/perfumes/lookup", url.Values{"q": {"duft"}}, cookie).Body.String()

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

	results := postAs(t, server, "/perfumes/lookup", url.Values{"q": {"duft"}}, cookie).Body.String()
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
