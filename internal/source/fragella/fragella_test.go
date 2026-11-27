package fragella_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"perfumelog/internal/source/fragella"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func fakeFragella(t *testing.T, requests *atomic.Int32) *fragella.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/usage" {
			http.ServeFile(w, r, "testdata/usage.json")
			return
		}
		requests.Add(1)
		http.ServeFile(w, r, "testdata/search.json")
	}))
	t.Cleanup(server.Close)
	return fragella.New("test-key", fragella.Options{BaseURL: server.URL})
}

func TestSearchAndDetailsCostOneRequest(t *testing.T) {
	var requests atomic.Int32
	client := fakeFragella(t, &requests)

	results, err := client.Search(t.Context(), "testwald")
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	candidates := results.Hits
	if len(candidates) != 2 || candidates[0].ReleaseYear != 2019 || candidates[0].Concentration != perfume.ConcentrationEDT {
		t.Fatalf("got %+v", candidates)
	}

	draft, err := client.Details(t.Context(), candidates[0].Reference)
	if err != nil {
		t.Fatalf("details: %v", err)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("got %d requests, want 1", got)
	}

	if draft.ListedSillage == nil || *draft.ListedSillage != 1 || draft.ListedLongevity == nil || *draft.ListedLongevity != 4 {
		t.Errorf("got sillage %v and longevity %v, want 1 and 4", draft.ListedSillage, draft.ListedLongevity)
	}
	if draft.ImageURL != "https://cdn.fragella.com/images/testwald.jpg" {
		t.Errorf("got image %q", draft.ImageURL)
	}
	// Only the first three accords count, and one of them is unknown.
	if want := []perfume.Direction{perfume.DirectionWoody, perfume.DirectionSpicy}; !slices.Equal(draft.Directions, want) {
		t.Errorf("got directions %v, want %v", draft.Directions, want)
	}
	if want := []perfume.Season{perfume.SeasonWinter, perfume.SeasonAutumn}; !slices.Equal(draft.Seasons, want) {
		t.Errorf("got seasons %v, want %v", draft.Seasons, want)
	}
	if want := []perfume.Occasion{perfume.OccasionWork}; !slices.Equal(draft.Occasions, want) {
		t.Errorf("got occasions %v, want %v", draft.Occasions, want)
	}
	wantNotes := []perfume.Note{
		{Layer: perfume.LayerTop, Name: "Apple"}, {Layer: perfume.LayerHeart, Name: "Cedar"}, {Layer: perfume.LayerBase, Name: "Musk"},
	}
	if !slices.Equal(draft.Notes, wantNotes) {
		t.Errorf("got notes %v, want %v", draft.Notes, wantNotes)
	}
}

func TestSearchSaysWhenThereMayBeMore(t *testing.T) {
	cases := []struct {
		name     string
		hits     int
		wantRest source.Rest
	}{
		{name: "fewer hits than asked for", hits: 9, wantRest: source.RestNone},
		{name: "as many hits as asked for", hits: 10, wantRest: source.RestPossible},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := "[" + strings.Repeat(`{"Name":"Testwald","Brand":"Haus Beispiel"},`, testCase.hits-1) + `{"Name":"Testwald","Brand":"Haus Beispiel"}]`
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(answer))
			}))
			defer server.Close()
			client := fragella.New("test-key", fragella.Options{BaseURL: server.URL})

			results, err := client.Search(t.Context(), "testwald")
			if err != nil {
				t.Fatalf("search: %v", err)
			}
			if got := len(results.Hits); got != testCase.hits {
				t.Errorf("got %d hits, want %d", got, testCase.hits)
			}
			if results.Rest != testCase.wantRest {
				t.Errorf("got rest %d, want %d", results.Rest, testCase.wantRest)
			}
		})
	}
}

func TestUnknownValuesStayOpen(t *testing.T) {
	var requests atomic.Int32
	client := fakeFragella(t, &requests)
	if _, err := client.Search(t.Context(), "testwald"); err != nil {
		t.Fatalf("search: %v", err)
	}

	draft, err := client.Details(t.Context(), "haus-ohne-pyramide")
	if err != nil {
		t.Fatalf("details: %v", err)
	}
	if draft.ListedSillage != nil || draft.ListedLongevity != nil || draft.Concentration != "" || draft.ReleaseYear != 0 {
		t.Errorf("got %+v, want open values", draft)
	}
	want := []perfume.Note{{Layer: perfume.LayerUnsorted, Name: "Rose"}, {Layer: perfume.LayerUnsorted, Name: "Oud"}}
	if !slices.Equal(draft.Notes, want) {
		t.Errorf("got notes %v, want %v", draft.Notes, want)
	}
}

func TestDetailsWithoutEarlierSearch(t *testing.T) {
	var requests atomic.Int32
	if _, err := fakeFragella(t, &requests).Details(t.Context(), "haus-testwald"); !errors.Is(err, source.ErrNoDetails) {
		t.Errorf("got error %v, want ErrNoDetails", err)
	}
}

// countingFragella answers every search with searchStatus and counts the usage calls.
func countingFragella(t *testing.T, searchStatus int, usageCalls *atomic.Int32) *fragella.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/usage" {
			usageCalls.Add(1)
			http.ServeFile(w, r, "testdata/usage.json")
			return
		}
		if searchStatus != http.StatusOK {
			w.WriteHeader(searchStatus)
			return
		}
		http.ServeFile(w, r, "testdata/search.json")
	}))
	t.Cleanup(server.Close)
	return fragella.New("test-key", fragella.Options{BaseURL: server.URL})
}

func wantRemaining(t *testing.T, client *fragella.Client, want int) {
	t.Helper()
	if remaining, err := client.Remaining(t.Context()); err != nil || remaining != want {
		t.Errorf("got %d and error %v, want %d", remaining, err, want)
	}
}

func TestRemainingAfterSearch(t *testing.T) {
	cases := []struct {
		name           string
		searchStatus   int
		wantRemaining  int
		wantUsageCalls int32
	}{
		{name: "a successful search is counted without asking", searchStatus: http.StatusOK, wantRemaining: 16, wantUsageCalls: 1},
		{name: "a failed search costs nothing", searchStatus: http.StatusServiceUnavailable, wantRemaining: 17, wantUsageCalls: 1},
		{name: "an empty quota asks again", searchStatus: http.StatusTooManyRequests, wantRemaining: 17, wantUsageCalls: 2},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var usageCalls atomic.Int32
			client := countingFragella(t, testCase.searchStatus, &usageCalls)
			wantRemaining(t, client, 17)
			_, err := client.Search(t.Context(), "testwald")
			if gotFailure, wantFailure := err != nil, testCase.searchStatus != http.StatusOK; gotFailure != wantFailure {
				t.Fatalf("got search error %v, want failure %v", err, wantFailure)
			}

			wantRemaining(t, client, testCase.wantRemaining)
			if got := usageCalls.Load(); got != testCase.wantUsageCalls {
				t.Errorf("got %d usage calls, want %d", got, testCase.wantUsageCalls)
			}
		})
	}
}

func TestSearchErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		want   error
	}{
		{name: "too many requests", status: http.StatusTooManyRequests, want: source.ErrQuota},
		{name: "payment required", status: http.StatusPaymentRequired, want: source.ErrQuota},
		{name: "service unavailable", status: http.StatusServiceUnavailable, want: source.ErrUnavailable},
		{name: "wrong key", status: http.StatusUnauthorized, want: source.ErrUnavailable},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(testCase.status)
			}))
			defer server.Close()
			client := fragella.New("test-key", fragella.Options{BaseURL: server.URL})

			if _, err := client.Search(t.Context(), "testwald"); !errors.Is(err, testCase.want) {
				t.Errorf("got error %v, want %v", err, testCase.want)
			}
		})
	}
}

func TestImageDownloadOnlyFromTheImageHost(t *testing.T) {
	images := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/huge.jpg" {
			_, _ = w.Write(make([]byte, fragella.MaxImageBytes+1))
			return
		}
		_, _ = w.Write([]byte("image"))
	}))
	defer images.Close()
	host := images.Listener.Addr().String()
	client := fragella.New("test-key", fragella.Options{ImageHost: host, ImageTransport: images.Client().Transport})

	cases := []struct {
		name    string
		address string
		wantErr bool
	}{
		{name: "allowed", address: images.URL + "/bottle.jpg"},
		{name: "plain http", address: "http://" + host + "/bottle.jpg", wantErr: true},
		{name: "other host", address: "https://example.com/bottle.jpg", wantErr: true},
		{name: "too big", address: images.URL + "/huge.jpg", wantErr: true},
		{name: "empty", wantErr: true},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			data, err := client.DownloadImage(t.Context(), testCase.address)
			if gotErr := err != nil; gotErr != testCase.wantErr {
				t.Fatalf("got error %v, want error %v", err, testCase.wantErr)
			}
			if err == nil && string(data) != "image" {
				t.Errorf("got %q, want the image", data)
			}
		})
	}
}
