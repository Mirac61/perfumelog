package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"perfumelog/internal/source/fragella"
	"testing"
)

func TestTitleImageFromFragella(t *testing.T) {
	picture := testJPEG(t, 3000, 3000)
	images := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bottle.jpg" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(picture)
	}))
	t.Cleanup(images.Close)
	options := fragella.Options{ImageHost: images.Listener.Addr().String(), ImageTransport: images.Client().Transport}

	cases := []struct {
		name       string
		source     string
		image      string
		wantPhotos int
	}{
		{name: "downloaded", source: "fragella", image: images.URL + "/bottle.jpg", wantPhotos: 1},
		{name: "download fails, perfume is saved", source: "fragella", image: images.URL + "/missing.jpg"},
		{name: "foreign address from the form", source: "fragella", image: "https://example.com/bottle.jpg"},
		{name: "manual entry never downloads", source: "manual", image: images.URL + "/bottle.jpg"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := newTestServer(t)
			cookie := signUp(t, server)
			newFakeSources().connect(t, server, true, options)

			createPerfume(t, server, cookie, url.Values{
				"name": {"Bildduft"}, "brand": {"Marke"}, "source": {testCase.source}, "image_url": {testCase.image},
			})

			var photos int
			if err := server.store.DB().QueryRowContext(t.Context(), `SELECT COUNT(*) FROM photos WHERE origin = 'source'`).Scan(&photos); err != nil {
				t.Fatalf("count photos: %v", err)
			}
			if photos != testCase.wantPhotos {
				t.Errorf("got %d title images, want %d", photos, testCase.wantPhotos)
			}
		})
	}
}

func TestSavedPerfumeKeepsItsSource(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	createPerfume(t, server, cookie, url.Values{
		"name": {"Quellduft"}, "brand": {"Marke"}, "source": {"scento"}, "source_reference": {"quellduft"},
	})

	var origin, reference, fetchedAt string
	if err := server.store.DB().QueryRowContext(t.Context(),
		`SELECT source, source_reference, source_fetched_at FROM perfumes`).Scan(&origin, &reference, &fetchedAt); err != nil {
		t.Fatalf("read source: %v", err)
	}
	if origin != "scento" || reference != "quellduft" || fetchedAt == "" {
		t.Errorf("got %q, %q, fetched at %q", origin, reference, fetchedAt)
	}
}
