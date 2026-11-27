package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLockoutMessageNamesTheWait(t *testing.T) {
	tests := []struct {
		name      string
		remaining time.Duration
		want      string
	}{
		{"full lock", 5 * time.Minute, "Zu viele Fehlversuche. Versuch es in 5 Minuten noch einmal."},
		{"rounds up", 3*time.Minute + time.Second, "Zu viele Fehlversuche. Versuch es in 4 Minuten noch einmal."},
		{"last minute", 20 * time.Second, "Zu viele Fehlversuche. Versuch es in 1 Minute noch einmal."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := lockoutMessage(test.remaining); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestPasswordFieldsCanBeShownAndFilled(t *testing.T) {
	tests := []struct {
		name         string
		withAccount  bool
		path         string
		autocomplete string
	}{
		{"login", true, "/login", `autocomplete="current-password"`},
		{"register", false, "/register", `autocomplete="new-password"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newTestServer(t)
			if test.withAccount {
				signUp(t, server)
			}

			body := getPage(t, server, test.path)
			for _, want := range []string{test.autocomplete, `autocomplete="username"`, `data-reveals="password"`, "/assets/js/show-password.js"} {
				if !strings.Contains(body, want) {
					t.Errorf("got page without %q, want it", want)
				}
			}
		})
	}
}

func getPage(t *testing.T, server *Server, path string) string {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	recorder := httptest.NewRecorder()
	server.routes().ServeHTTP(recorder, request)
	return recorder.Body.String()
}
