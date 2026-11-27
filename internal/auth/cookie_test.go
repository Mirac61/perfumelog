package auth

import (
	"net/http/httptest"
	"testing"
)

// Cookies gelten für alle Ports eines Hosts, und neben PerfumeLog laufen dort andere eigene Apps.
func TestSessionCookieNameBelongsToThisApp(t *testing.T) {
	recorder := httptest.NewRecorder()
	SetSessionCookie(recorder, "token", false)

	got := recorder.Result().Cookies()[0].Name
	if want := "perfumelog_session"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
