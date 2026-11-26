package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestCollectionSearchesAndFilters(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	createPerfume(t, server, cookie, url.Values{
		"name": {"Waldduft"}, "brand": {"Nord"}, "directions": {"woody"}, "notes_base": {"Vetiver"},
	})
	createPerfume(t, server, cookie, url.Values{
		"name": {"Rosenduft"}, "brand": {"Süd"}, "directions": {"floral"}, "fill_level": {"low"},
	})

	cases := []struct {
		name     string
		path     string
		want     []string
		unwanted []string
	}{
		{name: "everything", path: "/collection", want: []string{"2 Düfte", "1 fast leer", "Waldduft", "Rosenduft"}},
		{name: "search by note", path: "/collection?q=vetiver", want: []string{"Waldduft"}, unwanted: []string{"Rosenduft"}},
		{name: "by direction", path: "/collection?direction=floral", want: []string{"Rosenduft"}, unwanted: []string{"Waldduft"}},
		{name: "by fill level", path: "/collection?fill=low", want: []string{"Rosenduft"}, unwanted: []string{"Waldduft"}},
		{name: "numbers stay when filtered", path: "/collection?q=vetiver", want: []string{"2 Düfte"}},
		{name: "no matches", path: "/collection?q=gibtsnicht", want: []string{"Keine Treffer", "Filter zurücksetzen"}},
		{name: "unknown filter value is ignored", path: "/collection?direction=quatsch&fill=x", want: []string{"Waldduft", "Rosenduft"}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := getAs(t, server, testCase.path, cookie)
			if response.Code != http.StatusOK {
				t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
			}
			assertPage(t, response.Body.String(), testCase.want, testCase.unwanted)
		})
	}
}

func TestEmptyCollectionInvitesTheFirstEntry(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	page := getAs(t, server, "/collection", cookie).Body.String()
	if !strings.Contains(page, "Erstes Parfüm anlegen") {
		t.Errorf("got no invitation to add the first perfume")
	}
}

func TestFillLevelChangesWithOneRequest(t *testing.T) {
	server := newTestServer(t)
	owner := signUp(t, server)
	path := createPerfume(t, server, owner, url.Values{"name": {"Testduft"}, "brand": {"Marke"}})
	stranger := addSecondAccount(t, server)

	cases := []struct {
		name   string
		cookie *http.Cookie
		value  string
		status int
	}{
		{name: "owner", cookie: owner, value: "low", status: http.StatusSeeOther},
		{name: "unknown value", cookie: owner, value: "overflowing", status: http.StatusBadRequest},
		{name: "other account", cookie: stranger, value: "empty", status: http.StatusNotFound},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := postAs(t, server, path+"/fill-level", url.Values{"fill_level": {testCase.value}}, testCase.cookie)
			if response.Code != testCase.status {
				t.Errorf("got status %d, want %d", response.Code, testCase.status)
			}
		})
	}

	var stored string
	if err := server.store.DB().QueryRowContext(t.Context(), `SELECT fill_level FROM perfumes`).Scan(&stored); err != nil {
		t.Fatalf("read fill level: %v", err)
	}
	if stored != "low" {
		t.Errorf("got fill level %q, want low", stored)
	}
}
