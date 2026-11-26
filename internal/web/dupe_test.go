package web

import (
	"net/url"
	"strings"
	"testing"
)

func TestDupeLinksToTheOriginalInBothDirections(t *testing.T) {
	server := newTestServer(t)
	owner := signUp(t, server)
	stranger := addSecondAccount(t, server)
	createPerfume(t, server, stranger, url.Values{"name": {"Paragon"}, "brand": {"Initio"}})
	dupe := createPerfume(t, server, owner, url.Values{
		"name": {"Vintage Radio"}, "brand": {"Lattafa"}, "dupe_of_name": {" paragon "}, "dupe_of_brand": {"Initio"},
	})

	// A perfume of another account is never linked.
	page := getAs(t, server, dupe, owner).Body.String()
	assertPage(t, page, []string{"Dupe von", "paragon", "(Initio)"}, []string{`href="/perfumes/1"`})

	// The original joins the collection later.
	original := createPerfume(t, server, owner, url.Values{"name": {"Paragon"}, "brand": {"Initio"}})
	assertPage(t, getAs(t, server, dupe, owner).Body.String(), []string{`href="` + original + `"`}, nil)
	assertPage(t, getAs(t, server, original, owner).Body.String(),
		[]string{"Dupes davon in deiner Sammlung", `href="` + dupe + `"`, "Vintage Radio"}, nil)

	postAs(t, server, original+"/delete", url.Values{}, owner)
	// What the user typed stays, only the link is gone.
	assertPage(t, getAs(t, server, dupe, owner).Body.String(), []string{"Dupe von", "paragon (Initio)"}, []string{`href="` + original + `"`})
}

func TestDupeCanBeChanged(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	path := createPerfume(t, server, cookie, url.Values{"name": {"Klon"}, "brand": {"M"}, "dupe_of_name": {"Paragon"}})

	assertPage(t, getAs(t, server, path+"/edit", cookie).Body.String(), []string{`value="Paragon"`}, nil)

	postAs(t, server, path, url.Values{"name": {"Klon"}, "brand": {"M"}, "dupe_of_name": {strings.Repeat("a", 250)}}, cookie)

	page := getAs(t, server, path, cookie).Body.String()
	assertPage(t, page, []string{strings.Repeat("a", 200)}, []string{strings.Repeat("a", 201), "Paragon"})
}

func TestDupeBrandWithoutNameShowsTheError(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	response := postAs(t, server, "/perfumes", url.Values{"name": {"Klon"}, "brand": {"M"}, "dupe_of_brand": {"Initio"}}, cookie)

	assertPage(t, response.Body.String(), []string{"Beim Dupe fehlt der Name des Originals", `value="Initio"`}, nil)
}

func TestFormSuggestsOnlyOwnPerfumesAsOriginal(t *testing.T) {
	server := newTestServer(t)
	owner := signUp(t, server)
	stranger := addSecondAccount(t, server)
	createPerfume(t, server, stranger, url.Values{"name": {"Fremdduft"}, "brand": {"Fremdmarke"}})
	own := createPerfume(t, server, owner, url.Values{"name": {"Aventus"}, "brand": {"Creed"}})
	other := createPerfume(t, server, owner, url.Values{"name": {"Paragon"}, "brand": {"Initio"}})

	cases := []struct {
		name     string
		path     string
		want     []string
		unwanted []string
	}{
		{name: "new form", path: "/perfumes/new", want: []string{`<option value="Aventus">`, `<option value="Creed">`}, unwanted: []string{"Fremdduft", "Fremdmarke"}},
		{name: "edit form leaves out itself", path: own + "/edit", want: []string{`<option value="Paragon">`}, unwanted: []string{`<option value="Aventus">`, "Fremdduft"}},
		{name: "edit form of the other one", path: other + "/edit", want: []string{`<option value="Aventus">`}, unwanted: []string{`<option value="Paragon">`}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertPage(t, getAs(t, server, testCase.path, owner).Body.String(), testCase.want, testCase.unwanted)
		})
	}
}
