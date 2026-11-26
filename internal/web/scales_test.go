package web

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

// storedScales reads sillage and longevity (listed, own) and the liking; "-" stands for NULL.
func storedScales(t *testing.T, server *Server) string {
	t.Helper()
	var scales string
	if err := server.store.DB().QueryRowContext(t.Context(), `
		SELECT IFNULL(listed_sillage, '-') || IFNULL(own_sillage, '-') || IFNULL(listed_longevity, '-')
			|| IFNULL(own_longevity, '-') || IFNULL(liking, '-') FROM perfumes`).Scan(&scales); err != nil {
		t.Fatalf("read scales: %v", err)
	}
	return scales
}

func TestSlidersLeftOpenAreStoredAsNull(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	createPerfume(t, server, cookie, url.Values{
		"name": {"A"}, "brand": {"M"}, "listed_sillage": {"0"}, "own_sillage": {"0"},
		"listed_longevity": {"0"}, "own_longevity": {"0"}, "liking": {"0"},
	})

	if got := storedScales(t, server); got != "-----" {
		t.Errorf("got %q, want every scale NULL", got)
	}
}

func scaleForm(listedSillage, ownSillage, listedLongevity, ownLongevity string) url.Values {
	return url.Values{
		"listed_sillage": {listedSillage}, "own_sillage": {ownSillage},
		"listed_longevity": {listedLongevity}, "own_longevity": {ownLongevity},
	}
}

func TestScalesChangeOnTheDetailPage(t *testing.T) {
	server := newTestServer(t)
	owner := signUp(t, server)
	path := createPerfume(t, server, owner, url.Values{"name": {"A"}, "brand": {"M"}, "own_sillage": {"2"}, "liking": {"4"}})
	stranger := addSecondAccount(t, server)
	incomplete := scaleForm("1", "1", "1", "1")
	incomplete.Del("own_longevity")

	// The cases run in order against the same perfume.
	cases := []struct {
		name   string
		cookie *http.Cookie
		form   url.Values
		status int
		stored string
	}{
		{name: "owner", cookie: owner, form: scaleForm("3", "4", "5", "0"), status: http.StatusSeeOther, stored: "345-4"},
		{name: "out of range", cookie: owner, form: scaleForm("6", "1", "1", "1"), status: http.StatusBadRequest, stored: "345-4"},
		{name: "missing field erases nothing", cookie: owner, form: incomplete, status: http.StatusBadRequest, stored: "345-4"},
		{name: "other account", cookie: stranger, form: scaleForm("1", "1", "1", "1"), status: http.StatusNotFound, stored: "345-4"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := postAs(t, server, path+"/scales", testCase.form, testCase.cookie)
			if response.Code != testCase.status {
				t.Errorf("got status %d, want %d", response.Code, testCase.status)
			}
			if got := storedScales(t, server); got != testCase.stored {
				t.Errorf("got stored %q, want %q", got, testCase.stored)
			}
		})
	}

	t.Run("detail page offers the sliders with the stored values", func(t *testing.T) {
		page := getAs(t, server, path, owner).Body.String()
		assertPage(t, page, []string{fmt.Sprintf(`action="%s/scales"`, path), `name="own_sillage" type="range" min="0" max="5" step="1" value="4"`}, nil)
	})
}
