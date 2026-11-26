package web

import (
	"net/http"
	"net/url"
	"testing"
)

func TestCreditsNeedASession(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	cases := []struct {
		name   string
		cookie *http.Cookie
		status int
	}{
		{name: "signed out", cookie: &http.Cookie{Name: "stranger", Value: "x"}, status: http.StatusSeeOther}, //nolint:gosec // Testwert, den der Server nie setzt
		{name: "signed in", cookie: cookie, status: http.StatusOK},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := getAs(t, server, "/credits", testCase.cookie).Code; got != testCase.status {
				t.Errorf("got status %d, want %d", got, testCase.status)
			}
		})
	}
}

func TestScentTrailLinksToTheCredits(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	path := createPerfume(t, server, cookie, url.Values{"name": {"A"}, "brand": {"M"}, "notes_top": {"Bergamotte"}})

	assertPage(t, getAs(t, server, path, cookie).Body.String(), []string{`href="/credits"`, "Bildnachweis"}, nil)
}
