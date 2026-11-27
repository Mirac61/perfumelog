package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Über HTTP im VPN fehlt Sec-Fetch-Site, und bei "no-referrer" senden Browser "Origin: null" mit Formularen.
func TestReferrerPolicyKeepsOriginOnOwnForms(t *testing.T) {
	handler := securityHeaders(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/login", nil))

	got := recorder.Header().Get("Referrer-Policy")
	if want := "same-origin"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
