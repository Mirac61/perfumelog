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
		{name: "unknown filter value is ignored", path: "/collection?direction=quatsch&fill=x&sort=nonsense", want: []string{"Waldduft", "Rosenduft"}},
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

	t.Run("sort by brand flips order", func(t *testing.T) {
		byBrand := getAs(t, server, "/collection?sort=brand", cookie).Body.String()
		nordPos := strings.Index(byBrand, "Waldduft")
		suedPos := strings.Index(byBrand, "Rosenduft")
		if nordPos < 0 || suedPos < 0 || nordPos > suedPos {
			t.Errorf("got Waldduft (Nord) at %d and Rosenduft (Süd) at %d, want Nord before Süd", nordPos, suedPos)
		}
	})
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
	path := createPerfume(t, server, owner, url.Values{"name": {"Testduft"}, "brand": {"Marke"}, "size_ml": {"100"}})
	sizelessPath := createPerfume(t, server, owner, url.Values{"name": {"OhneGroesse"}, "brand": {"Marke"}})
	stranger := addSecondAccount(t, server)

	t.Run("set remaining_ml updates fill_level and stores remaining_ml", func(t *testing.T) {
		response := postAs(t, server, path+"/fill-level", url.Values{"remaining_ml": {"15"}}, owner)
		if response.Code != http.StatusSeeOther {
			t.Fatalf("got status %d, want %d", response.Code, http.StatusSeeOther)
		}
		assertStoredFillAndRemaining(t, server, 1, "low", 15, true)
	})

	t.Run("tapping a fill_level clears remaining_ml", func(t *testing.T) {
		response := postAs(t, server, path+"/fill-level", url.Values{"fill_level": {"full"}}, owner)
		if response.Code != http.StatusSeeOther {
			t.Fatalf("got status %d, want %d", response.Code, http.StatusSeeOther)
		}
		assertStoredFillAndRemaining(t, server, 1, "full", 0, false)
	})

	badCases := []struct {
		name       string
		targetPath string
		cookie     *http.Cookie
		form       url.Values
		status     int
	}{
		{name: "unknown fill_level", targetPath: path, cookie: owner, form: url.Values{"fill_level": {"overflowing"}}, status: http.StatusBadRequest},
		{name: "remaining above size", targetPath: path, cookie: owner, form: url.Values{"remaining_ml": {"150"}}, status: http.StatusBadRequest},
		{name: "remaining non-numeric", targetPath: path, cookie: owner, form: url.Values{"remaining_ml": {"abc"}}, status: http.StatusBadRequest},
		{name: "empty body", targetPath: path, cookie: owner, form: url.Values{}, status: http.StatusBadRequest},
		{name: "both fill_level and remaining_ml", targetPath: path, cookie: owner, form: url.Values{"fill_level": {"half"}, "remaining_ml": {"50"}}, status: http.StatusBadRequest},
		{name: "other account with remaining_ml", targetPath: path, cookie: stranger, form: url.Values{"remaining_ml": {"5"}}, status: http.StatusNotFound},
		{name: "other account with fill_level", targetPath: path, cookie: stranger, form: url.Values{"fill_level": {"empty"}}, status: http.StatusNotFound},
		{name: "perfume without size", targetPath: sizelessPath, cookie: owner, form: url.Values{"remaining_ml": {"5"}}, status: http.StatusBadRequest},
	}

	for _, testCase := range badCases {
		t.Run(testCase.name, func(t *testing.T) {
			response := postAs(t, server, testCase.targetPath+"/fill-level", testCase.form, testCase.cookie)
			if response.Code != testCase.status {
				t.Errorf("got status %d, want %d", response.Code, testCase.status)
			}
		})
	}

	assertStoredFillAndRemaining(t, server, 1, "full", 0, false)
	assertStoredFillAndRemaining(t, server, 2, "full", 0, false)
}

func assertStoredFillAndRemaining(t *testing.T, server *Server, id int, wantLevel string, wantRemaining int, wantHasRemaining bool) {
	t.Helper()
	var storedLevel string
	var storedRemaining *int
	if err := server.store.DB().QueryRowContext(t.Context(), `SELECT fill_level, remaining_ml FROM perfumes WHERE id = ?`, id).Scan(&storedLevel, &storedRemaining); err != nil {
		t.Fatalf("read perfume %d: %v", id, err)
	}
	if storedLevel != wantLevel {
		t.Errorf("got fill_level %q, want %q", storedLevel, wantLevel)
	}
	hasRemaining := storedRemaining != nil
	if hasRemaining != wantHasRemaining {
		t.Fatalf("got hasRemaining %v, want %v", hasRemaining, wantHasRemaining)
	}
	if wantHasRemaining && *storedRemaining != wantRemaining {
		t.Errorf("got remaining_ml %d, want %d", *storedRemaining, wantRemaining)
	}
}
