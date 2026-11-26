package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestPerfumeFormsAreLimitedTo64KB(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	path := createPerfume(t, server, cookie, url.Values{"name": {"Duft"}, "brand": {"Marke"}})
	huge := url.Values{"name": {"Duft"}, "brand": {"Marke"}, "personal_note": {strings.Repeat("a", maxFormBytes)}}

	for _, target := range []string{"/perfumes", path} {
		t.Run(target, func(t *testing.T) {
			if got := postAs(t, server, target, huge, cookie).Code; got != http.StatusBadRequest {
				t.Errorf("got status %d, want %d", got, http.StatusBadRequest)
			}
		})
	}
}

func TestPhotosDoNotCountAsPageViews(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	path := createPerfume(t, server, cookie, url.Values{"name": {"Duft"}, "brand": {"Marke"}})
	uploadPhoto(t, server, cookie, path, "photo", testJPEG(t, 10, 10))
	handler := server.routes()

	for i := range 301 {
		if got := serve(t, handler, "/photos/1", cookie); got != http.StatusOK {
			t.Fatalf("photo request %d: got status %d, want %d", i+1, got, http.StatusOK)
		}
	}
}

func TestOldLoginFailuresAreForgotten(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	lockout := newLoginLockout()
	lockout.now = func() time.Time { return now }

	for range maxLoginFailures - 1 {
		lockout.fail("ip:a", "mail:a")
	}
	now = now.Add(lockoutDuration + time.Second)
	lockout.fail("ip:b")

	if got := len(lockout.attempts); got != 1 {
		t.Errorf("got %d entries, want only the fresh one", got)
	}
	lockout.fail("ip:a")
	if got := lockout.locked("ip:a"); got > 0 {
		t.Errorf("got a lock of %s from failures long ago", got)
	}
}
