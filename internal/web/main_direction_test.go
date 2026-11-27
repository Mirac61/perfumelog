package web

import (
	"net/http"
	"net/url"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"regexp"
	"testing"
)

func TestMainDirectionIsSavedAndOfferedAgain(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	cases := []struct {
		name         string
		chosen       string
		wantSelected string
	}{
		{name: "chosen", chosen: "woody", wantSelected: "woody"},
		{name: "left on automatic", chosen: "", wantSelected: ""},
	}

	selected := regexp.MustCompile(`(?s)<select[^>]*name="main_direction".*?</select>`)
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			form := url.Values{"name": {testCase.name}, "brand": {"M"}, "directions": {"citrus_fresh", "woody"}}
			if testCase.chosen != "" {
				form.Set("main_direction", testCase.chosen)
			}
			path := createPerfume(t, server, cookie, form)

			field := selected.FindString(getAs(t, server, path+"/edit", cookie).Body.String())

			if !regexp.MustCompile(`<option[^>]*value="` + testCase.wantSelected + `"[^>]*\sselected`).MatchString(field) {
				t.Errorf("got field %q, want option %q selected", field, testCase.wantSelected)
			}
		})
	}
}

func TestUnknownMainDirectionIsRejected(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	form := url.Values{"name": {"A"}, "brand": {"M"}, "main_direction": {"fantasy"}}

	if got := postAs(t, server, "/perfumes", form, cookie).Code; got != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", got, http.StatusBadRequest)
	}
}

func TestDraftTakesTheStrongestDirectionOfTheSource(t *testing.T) {
	cases := []struct {
		name       string
		directions []perfume.Direction
		want       perfume.Direction
	}{
		{name: "no direction"},
		{name: "first one wins", directions: []perfume.Direction{perfume.DirectionWoody, perfume.DirectionCitrusFresh}, want: perfume.DirectionWoody},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			form := formFromDraft(perfume.Draft{Directions: testCase.directions}, source.Candidate{})
			if form.MainDirection != testCase.want {
				t.Errorf("got %q, want %q", form.MainDirection, testCase.want)
			}
		})
	}
}
