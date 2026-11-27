package web

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"perfumelog/internal/settings"
	"perfumelog/internal/source/fragella"
	"perfumelog/internal/source/scento"
	"strings"
	"sync"
	"testing"
	"time"
)

func testSettingsCipher(t *testing.T) *settings.Cipher {
	t.Helper()
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	cipher, err := settings.NewCipher(key)
	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}
	return cipher
}

func TestSettingsTheme(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	page := getAs(t, server, "/settings", cookie).Body.String()
	assertPage(t, page, []string{`data-theme="system"`, "System", "Hell", "Dunkel"}, nil)

	response := postAs(t, server, "/settings/theme", url.Values{"theme": {"dark"}}, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("save theme: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	page = getAs(t, server, "/", cookie).Body.String()
	assertPage(t, page, []string{`data-theme="dark"`}, nil)

	response = postAs(t, server, "/settings/theme", url.Values{"theme": {"sepia"}}, cookie)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid theme: got status %d, want %d", response.Code, http.StatusUnprocessableEntity)
	}
	page = getAs(t, server, "/", cookie).Body.String()
	assertPage(t, page, []string{`data-theme="dark"`}, nil)

	secondCookie := addSecondAccount(t, server)
	page = getAs(t, server, "/", secondCookie).Body.String()
	assertPage(t, page, []string{`data-theme="system"`}, nil)
}

func TestSettingsFragellaKey(t *testing.T) {
	server := newTestServer(t)
	server.config.SettingsCipher = testSettingsCipher(t)
	cookie := signUp(t, server)
	const apiKey = "test-fragella-secret" //nolint:gosec // Testwert für den lokalen Testserver

	page := getAs(t, server, "/settings", cookie).Body.String()
	assertPage(t, page, []string{"API-Schlüssel bei Fragella erstellen", "https://api.fragella.com/dashboard.html", `name="api_key"`}, nil)
	response := postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {apiKey}}, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("save key: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	page = getAs(t, server, "/settings?saved=key", cookie).Body.String()
	assertPage(t, page, []string{"Schlüssel eingerichtet", noticeKeySaved, "Zum Ersetzen zuerst löschen"}, []string{apiKey, `name="api_key"`, "Neuer API-Schlüssel"})

	record, err := server.settings.Get(t.Context(), 1)
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if strings.Contains(string(record.FragellaAPIKey), apiKey) {
		t.Fatal("got plaintext key in database, want ciphertext")
	}
	decrypted, err := server.config.SettingsCipher.Decrypt(record.FragellaAPIKey)
	if err != nil {
		t.Fatalf("decrypt key: %v", err)
	}
	if decrypted != apiKey {
		t.Errorf("got decrypted key %q, want %q", decrypted, apiKey)
	}
	if server.lookup.fragellaFor(1) == nil {
		t.Fatal("got no Fragella client after saving, want one")
	}

	secondCookie := addSecondAccount(t, server)
	page = getAs(t, server, "/settings", secondCookie).Body.String()
	assertPage(t, page, []string{"Noch kein Schlüssel eingerichtet"}, []string{apiKey, "Neuer API-Schlüssel"})
	if server.lookup.fragellaFor(2) != nil {
		t.Fatal("got Fragella client for second account, want none")
	}

	response = postAs(t, server, "/settings/fragella-key/delete", nil, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("delete key: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	if server.lookup.fragellaFor(1) != nil {
		t.Fatal("got Fragella client after deleting, want none")
	}
	page = getAs(t, server, "/settings", cookie).Body.String()
	assertPage(t, page, []string{"Noch kein Schlüssel eingerichtet"}, []string{apiKey})
}

func TestSettingsKeyCannotBeReplaced(t *testing.T) {
	server := newTestServer(t)
	server.config.SettingsCipher = testSettingsCipher(t)
	cookie := signUp(t, server)

	response := postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"first-key"}}, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("save first key: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	firstClient := server.lookup.fragellaFor(1)
	response = postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"second-key"}}, cookie)
	if response.Code != http.StatusConflict {
		t.Fatalf("replace key: got status %d, want %d", response.Code, http.StatusConflict)
	}
	if server.lookup.fragellaFor(1) != firstClient {
		t.Fatal("got replacement client after rejected request, want original")
	}
	record, err := server.settings.Get(t.Context(), 1)
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	decrypted, err := server.config.SettingsCipher.Decrypt(record.FragellaAPIKey)
	if err != nil {
		t.Fatalf("decrypt key: %v", err)
	}
	if decrypted != "first-key" {
		t.Errorf("got stored key %q, want first-key", decrypted)
	}
}

func TestSettingsKeyRequiresEncryption(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	response := postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"not-saved"}}, cookie)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("save without cipher: got status %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
	record, err := server.settings.Get(t.Context(), 1)
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if len(record.FragellaAPIKey) != 0 {
		t.Fatal("got stored key without encryption, want none")
	}
}

func TestFragellaKeyChangeWithoutRestart(t *testing.T) {
	server := newTestServer(t)
	server.config.SettingsCipher = testSettingsCipher(t)
	cookie := signUp(t, server)

	var mu sync.Mutex
	var receivedKeys []string
	fragellaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/usage" {
			_, _ = w.Write([]byte(`{"usage":{"requests_remaining":17}}`))
			return
		}
		mu.Lock()
		receivedKeys = append(receivedKeys, r.Header.Get("x-api-key"))
		mu.Unlock()
		_, _ = w.Write([]byte(`[{"_id":"fragelladuft","Name":"Fragelladuft","Brand":"Haus Beispiel"}]`))
	}))
	t.Cleanup(fragellaServer.Close)

	scentoServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(scentoHits))
	}))
	t.Cleanup(scentoServer.Close)
	server.fragellaOptions = fragella.Options{BaseURL: fragellaServer.URL}
	server.lookup = newLookup(nil, scento.New(scentoServer.URL))

	response := postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"first-key"}}, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("save first key: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	firstAddress := searchAddress(t, server, cookie)
	page := getAs(t, server, firstAddress, cookie).Body.String()
	assertPage(t, page, []string{"Fragelladuft"}, []string{"Scentoduft"})

	response = postAs(t, server, "/settings/fragella-key/delete", nil, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("delete first key: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	response = postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"second-key"}}, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("save second key: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	page = getAs(t, server, firstAddress, cookie).Body.String()
	assertPage(t, page, []string{noticeExpired}, nil)
	page = searchPage(t, server, cookie, url.Values{"q": {"duft"}})
	assertPage(t, page, []string{"Fragelladuft"}, nil)

	response = postAs(t, server, "/settings/fragella-key/delete", nil, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("delete key: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	page = searchPage(t, server, cookie, url.Values{"q": {"duft"}})
	assertPage(t, page, []string{"Scentoduft"}, []string{"Fragelladuft"})

	mu.Lock()
	defer mu.Unlock()
	if len(receivedKeys) != 2 || receivedKeys[0] != "first-key" || receivedKeys[1] != "second-key" {
		t.Errorf("got API keys %v, want [first-key second-key]", receivedKeys)
	}
}

func TestKeyChangeWaitsForRunningSearch(t *testing.T) {
	server := newTestServer(t)
	server.config.SettingsCipher = testSettingsCipher(t)
	cookie := signUp(t, server)

	started := make(chan struct{})
	release := make(chan struct{})
	requests := make(chan string, 2)
	var firstRequest sync.Once
	fragellaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/usage" {
			_, _ = w.Write([]byte(`{"usage":{"requests_remaining":17}}`))
			return
		}
		requests <- r.Header.Get("x-api-key")
		firstRequest.Do(func() {
			close(started)
			<-release
		})
		_, _ = w.Write([]byte(`[{"_id":"fragelladuft","Name":"Fragelladuft","Brand":"Haus Beispiel"}]`))
	}))
	t.Cleanup(fragellaServer.Close)
	server.fragellaOptions = fragella.Options{BaseURL: fragellaServer.URL}
	server.lookup = newLookup(nil, scento.New("http://127.0.0.1:1"))

	response := postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"first-key"}}, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("save first key: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	firstDone := make(chan int, 1)
	go func() {
		firstDone <- postAs(t, server, "/perfumes/lookup", url.Values{"q": {"duft"}}, cookie).Code
	}()
	<-started

	replaced := make(chan int, 1)
	go func() {
		deleted := postAs(t, server, "/settings/fragella-key/delete", nil, cookie).Code
		if deleted != http.StatusSeeOther {
			replaced <- deleted
			return
		}
		replaced <- postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"second-key"}}, cookie).Code
	}()
	select {
	case status := <-replaced:
		t.Fatalf("replacement finished during old search with status %d, want it to wait", status)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	if status := <-firstDone; status != http.StatusSeeOther {
		t.Fatalf("first search: got status %d, want %d", status, http.StatusSeeOther)
	}
	if status := <-replaced; status != http.StatusSeeOther {
		t.Fatalf("replace key: got status %d, want %d", status, http.StatusSeeOther)
	}
	if address := searchAddress(t, server, cookie); address == "" {
		t.Fatal("got no search address with replacement key")
	}
	close(requests)
	firstKey := <-requests
	secondKey := <-requests
	if firstKey != "first-key" || secondKey != "second-key" {
		t.Errorf("got request keys %q and %q, want first-key and second-key", firstKey, secondKey)
	}
}

func TestConcurrentKeySaveAndDeleteStayConsistent(t *testing.T) {
	server := newTestServer(t)
	server.config.SettingsCipher = testSettingsCipher(t)
	cookie := signUp(t, server)
	usedKeys := make(chan string, 10)
	fragellaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		usedKeys <- r.Header.Get("x-api-key")
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(fragellaServer.Close)
	server.fragellaOptions = fragella.Options{BaseURL: fragellaServer.URL}

	for range 10 {
		response := postAs(t, server, "/settings/fragella-key/delete", nil, cookie)
		if response.Code != http.StatusSeeOther {
			t.Fatalf("prepare empty settings: got status %d, want %d", response.Code, http.StatusSeeOther)
		}
		start := make(chan struct{})
		results := make(chan int, 2)
		go func() {
			<-start
			results <- postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"concurrent-key"}}, cookie).Code
		}()
		go func() {
			<-start
			results <- postAs(t, server, "/settings/fragella-key/delete", nil, cookie).Code
		}()
		close(start)
		for range 2 {
			if status := <-results; status != http.StatusSeeOther {
				t.Fatalf("concurrent change: got status %d, want %d", status, http.StatusSeeOther)
			}
		}

		assertKeyAndClientMatch(t, server, cookie, usedKeys)
	}
}

func assertKeyAndClientMatch(t *testing.T, server *Server, cookie *http.Cookie, usedKeys <-chan string) {
	t.Helper()
	record, err := server.settings.Get(t.Context(), 1)
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	client := server.lookup.fragellaFor(1)
	if len(record.FragellaAPIKey) == 0 {
		if client != nil {
			t.Fatal("got client without database key, want both empty")
		}
		return
	}
	if client == nil {
		t.Fatal("got database key without client, want both present")
	}
	searchAddress(t, server, cookie)
	usedKey := <-usedKeys
	decrypted, err := server.config.SettingsCipher.Decrypt(record.FragellaAPIKey)
	if err != nil {
		t.Fatalf("decrypt key: %v", err)
	}
	if usedKey != decrypted {
		t.Errorf("got client key %q, want database key %q", usedKey, decrypted)
	}
}

func TestEncryptedKeySurvivesRestart(t *testing.T) {
	dataDir := t.TempDir()
	config := Config{
		DataDir:        dataDir,
		AllowedHosts:   []string{"example.com"},
		SetupToken:     "test-token",
		SettingsCipher: testSettingsCipher(t),
	}
	server, err := New(config)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	cookie := signUp(t, server)
	response := postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"restart-key"}}, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("save key: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	if err := server.Close(); err != nil {
		t.Fatalf("close server: %v", err)
	}

	restored, err := New(config)
	if err != nil {
		t.Fatalf("restore server: %v", err)
	}
	if restored.lookup.fragellaFor(1) == nil {
		t.Fatal("got no restored Fragella client, want one")
	}
	if err := restored.Close(); err != nil {
		t.Fatalf("close restored server: %v", err)
	}

	config.SettingsCipher = nil
	_, err = New(config)
	if err == nil || !strings.Contains(err.Error(), "SETTINGS_ENCRYPTION_KEY") {
		t.Fatalf("got restart error %v, want missing encryption key", err)
	}
}

func TestFragellaServerKeyOverridesSettings(t *testing.T) {
	server, err := New(Config{
		DataDir:        t.TempDir(),
		AllowedHosts:   []string{"example.com"},
		SetupToken:     "test-token",
		FragellaAPIKey: "server-key",
	})
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	server.lookup = newLookup(nil, scento.New("http://127.0.0.1:1"))
	cookie := signUp(t, server)

	page := getAs(t, server, "/settings", cookie).Body.String()
	assertPage(t, page, []string{"Über Serverkonfiguration eingerichtet", "FRAGELLA_API_KEY"}, []string{"server-key"})
	response := postAs(t, server, "/settings/fragella-key", url.Values{"api_key": {"other-key"}}, cookie)
	if response.Code != http.StatusConflict {
		t.Fatalf("save over server key: got status %d, want %d", response.Code, http.StatusConflict)
	}
	response = postAs(t, server, "/settings/fragella-key/delete", nil, cookie)
	if response.Code != http.StatusConflict {
		t.Fatalf("delete server key: got status %d, want %d", response.Code, http.StatusConflict)
	}
}

func TestSettingsRequireLogin(t *testing.T) {
	server := newTestServer(t)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/settings", nil)
	response := httptest.NewRecorder()
	server.routes().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("get settings without login: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
}
