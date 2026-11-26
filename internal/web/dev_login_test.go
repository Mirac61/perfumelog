package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDevNoLoginRequiresLoopbackAddress(t *testing.T) {
	cases := []struct {
		name       string
		listenAddr string
		devNoLogin string
		wantErr    bool
	}{
		{name: "IPv4 loopback", listenAddr: "127.0.0.1:8090", devNoLogin: "true"},
		{name: "localhost", listenAddr: "localhost:8090", devNoLogin: "true"},
		{name: "IPv6 loopback", listenAddr: "[::1]:8090", devNoLogin: "true"},
		{name: "all interfaces", listenAddr: ":8090", devNoLogin: "true", wantErr: true},
		{name: "default address", devNoLogin: "true", wantErr: true},
		{name: "all IPv4 interfaces", listenAddr: "0.0.0.0:8090", devNoLogin: "true", wantErr: true},
		{name: "network address", listenAddr: "192.0.2.5:8090", devNoLogin: "true", wantErr: true},
		{name: "login stays on for the Pi", listenAddr: ":8090"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("LISTEN_ADDR", testCase.listenAddr)
			t.Setenv("DEV_NO_LOGIN", testCase.devNoLogin)
			t.Setenv("ALLOWED_HOSTS", "localhost")
			t.Setenv("DATA_DIR", t.TempDir())
			t.Setenv("SETUP_TOKEN", "test-token")

			config, err := LoadConfig()

			if gotErr := err != nil; gotErr != testCase.wantErr {
				t.Fatalf("got error %v, want error %v", err, testCase.wantErr)
			}
			if err != nil {
				return
			}
			if want := testCase.devNoLogin == "true"; config.DevNoLogin != want {
				t.Errorf("got DevNoLogin %v, want %v", config.DevNoLogin, want)
			}
		})
	}
}

func get(t *testing.T, server *Server, path string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	recorder := httptest.NewRecorder()
	server.routes().ServeHTTP(recorder, request)
	return recorder
}

func countAccounts(t *testing.T, server *Server) int {
	t.Helper()
	var accounts int
	if err := server.store.DB().QueryRowContext(t.Context(), `SELECT COUNT(*) FROM users`).Scan(&accounts); err != nil {
		t.Fatalf("count accounts: %v", err)
	}
	return accounts
}

func TestDevNoLoginOpensPagesWithoutSession(t *testing.T) {
	cases := []struct {
		name       string
		hasAccount bool
	}{
		{name: "empty database"},
		{name: "existing account", hasAccount: true},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := newTestServer(t)
			if testCase.hasAccount {
				postRegister(t, server, "test@example.com", "ein langes passwort", "test-token")
			}
			server.config.DevNoLogin = true

			for range 2 {
				if response := get(t, server, "/"); response.Code != http.StatusOK {
					t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
				}
			}

			if accounts := countAccounts(t, server); accounts != 1 {
				t.Errorf("got %d accounts, want 1", accounts)
			}
		})
	}
}

func TestDevNoLoginSkipsLoginPages(t *testing.T) {
	server := newTestServer(t)
	server.config.DevNoLogin = true

	for _, path := range []string{"/login", "/register"} {
		t.Run(path, func(t *testing.T) {
			response := get(t, server, path)
			if location := response.Header().Get("Location"); location != "/" {
				t.Errorf("got status %d to %q, want a redirect to /", response.Code, location)
			}
		})
	}
}
