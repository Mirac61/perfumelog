package web

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"perfumelog/internal/source/scento"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	server, err := New(Config{
		DataDir:      t.TempDir(),
		AllowedHosts: []string{"example.com"},
		CookieSecure: false,
		SetupToken:   "test-token",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	// No test may reach a real API.
	server.lookup = newLookup(nil, scento.New("http://127.0.0.1:1"))
	return server
}

func TestProtectedRouteRedirects(t *testing.T) {
	server := newTestServer(t)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	server.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("GET / = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	if location := rec.Header().Get("Location"); location != "/login?next=%2F" {
		t.Fatalf("Location = %q, want %q", location, "/login?next=%2F")
	}
}

func TestLoginWrongTokenRejected(t *testing.T) {
	server := newTestServer(t)

	rec := postRegister(t, server, "test@example.com", "ein langes passwort", "falscher-token")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("falscher Token = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
}

func TestSecondRegistrationRejected(t *testing.T) {
	server := newTestServer(t)

	if rec := postRegister(t, server, "first@example.com", "ein langes passwort", "test-token"); rec.Code != http.StatusSeeOther {
		t.Fatalf("erste Registrierung = %d, want %d", rec.Code, http.StatusSeeOther)
	}

	rec := postRegister(t, server, "second@example.com", "noch ein passwort", "test-token")
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("zweite Registrierung = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	if location := rec.Header().Get("Location"); location != "/login" {
		t.Fatalf("Location = %q, want %q", location, "/login")
	}
}

func TestForeignOriginRejected(t *testing.T) {
	server := newTestServer(t)

	form := url.Values{"email": {"test@example.com"}, "password": {"ein langes passwort"}}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://evil.example.com")
	rec := httptest.NewRecorder()
	server.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("fremder Origin = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestFailedLoginIsLogged(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	server := newTestServer(t)
	if rec := postLogin(t, server, "test@example.com", "falsches passwort"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("Login = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	line := output.String()
	if !strings.Contains(line, "login failed") {
		t.Errorf("got %q, want a failed login", line)
	}
	if !strings.Contains(line, "email=test@example.com") {
		t.Errorf("got %q, want the attempted email", line)
	}
}

func TestLoginLockout(t *testing.T) {
	server := newTestServer(t)

	for i := range 5 {
		rec := postLogin(t, server, "test@example.com", "falsches passwort")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("Versuch %d = %d, want %d", i+1, rec.Code, http.StatusUnauthorized)
		}
	}

	rec := postLogin(t, server, "test@example.com", "falsches passwort")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("nach 5 Fehlversuchen = %d, want %d", rec.Code, http.StatusTooManyRequests)
	}
}

func TestAuthenticatedHome(t *testing.T) {
	server := newTestServer(t)

	reg := postRegister(t, server, "test@example.com", "ein langes passwort", "test-token")
	if reg.Code != http.StatusSeeOther {
		t.Fatalf("Registrierung = %d, want %d", reg.Code, http.StatusSeeOther)
	}
	cookie := reg.Result().Cookies()[0]

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	server.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / mit Sitzung = %d, want %d", rec.Code, http.StatusOK)
	}
}

func postLogin(t *testing.T, server *Server, email, password string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{"email": {email}, "password": {password}}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	server.routes().ServeHTTP(rec, req)
	return rec
}

func postRegister(t *testing.T, server *Server, email, password, token string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{"email": {email}, "password": {password}, "setup_token": {token}}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	server.routes().ServeHTTP(rec, req)
	return rec
}
