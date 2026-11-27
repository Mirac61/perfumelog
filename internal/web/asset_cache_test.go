package web

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"perfumelog/ui/assets"
	"testing"
)

func getAsset(t *testing.T, handler http.Handler, path string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com"+path, nil)
	request.Header = header
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func wantNotModified(t *testing.T, handler http.Handler, path, tag string) {
	t.Helper()
	again := getAsset(t, handler, path, http.Header{"Accept-Encoding": {"gzip"}, "If-None-Match": {tag}})
	if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
		t.Errorf("got status %d with %d bytes, want an empty 304", again.Code, again.Body.Len())
	}
}

func TestAssetCaching(t *testing.T) {
	handler := newTestServer(t).routes()
	bundles, err := fs.Glob(assets.Files, "js/shadcn-templ-*.js")
	if err != nil || len(bundles) != 1 {
		t.Fatalf("got bundles %v and error %v, want one", bundles, err)
	}

	const forever, askAgain = "public, max-age=31536000, immutable", "no-cache"
	cases := []struct {
		name         string
		path         string
		wantPolicy   string
		wantEncoding string
	}{
		{name: "bundle with a hash in its name", path: "/assets/" + bundles[0], wantPolicy: forever, wantEncoding: "gzip"},
		{name: "font", path: "/assets/fonts/bricolage-grotesque-600-latin.woff2", wantPolicy: forever},
		{name: "stylesheet", path: "/assets/css/output.css", wantPolicy: askAgain, wantEncoding: "gzip"},
		{name: "script without a hash", path: "/assets/js/loading.js", wantPolicy: askAgain, wantEncoding: "gzip"},
		{name: "picture", path: "/assets/notes/rose.jpg", wantPolicy: askAgain},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			first := getAsset(t, handler, testCase.path, http.Header{"Accept-Encoding": {"gzip"}})
			if first.Code != http.StatusOK {
				t.Fatalf("got status %d, want 200", first.Code)
			}
			if got := first.Header().Get("Cache-Control"); got != testCase.wantPolicy {
				t.Errorf("got Cache-Control %q, want %q", got, testCase.wantPolicy)
			}
			if got := first.Header().Get("Content-Encoding"); got != testCase.wantEncoding {
				t.Errorf("got Content-Encoding %q, want %q", got, testCase.wantEncoding)
			}

			wantNotModified(t, handler, testCase.path, first.Header().Get("ETag"))
		})
	}
}

func TestMissingAssetIsNotKept(t *testing.T) {
	response := getAsset(t, newTestServer(t).routes(), "/assets/js/shadcn-templ-0000000000000000.js", http.Header{})

	if response.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want 404", response.Code)
	}
	if got := response.Header().Get("Cache-Control"); got != "" {
		t.Errorf("got Cache-Control %q, want none", got)
	}
}
