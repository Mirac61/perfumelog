package web

import (
	"net/http"
	"net/url"
	"perfumelog/internal/perfume"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	cases := []struct {
		value string
		want  int
		valid bool
	}{
		{value: "", valid: true},
		{value: "0", valid: true},
		{value: "1", want: 1, valid: true},
		{value: "5", want: 5, valid: true},
		{value: "6"},
		{value: "-1"},
		{value: "x"},
	}

	for _, testCase := range cases {
		t.Run(testCase.value, func(t *testing.T) {
			level, valid := parseLevel(testCase.value)
			if valid != testCase.valid {
				t.Fatalf("got valid %v, want %v", valid, testCase.valid)
			}
			got := 0
			if level != nil {
				got = *level
			}
			isOpen := level == nil
			if got != testCase.want || (testCase.want == 0 && !isOpen) {
				t.Errorf("got level %d (open %v), want %d", got, isOpen, testCase.want)
			}
		})
	}
}

func TestPerfumeUpdateWithRemainingML(t *testing.T) {
	cases := []struct {
		name             string
		form             url.Values
		wantStatus       int
		wantError        string
		wantLevel        string
		wantRemaining    int
		wantHasRemaining bool
	}{
		{
			name:             "same level keeps remaining",
			form:             url.Values{"name": {"Neu"}, "brand": {"Marke"}, "fill_level": {"low"}, "size_ml": {"100"}},
			wantStatus:       http.StatusSeeOther,
			wantLevel:        "low",
			wantRemaining:    15,
			wantHasRemaining: true,
		},
		{
			name:             "different level clears remaining",
			form:             url.Values{"name": {"Start"}, "brand": {"Marke"}, "fill_level": {"full"}, "size_ml": {"100"}},
			wantStatus:       http.StatusSeeOther,
			wantLevel:        "full",
			wantHasRemaining: false,
		},
		{
			name:             "same level with smaller valid size recalculates level",
			form:             url.Values{"name": {"Start"}, "brand": {"Marke"}, "fill_level": {"low"}, "size_ml": {"18"}},
			wantStatus:       http.StatusSeeOther,
			wantLevel:        "full",
			wantRemaining:    15,
			wantHasRemaining: true,
		},
		{
			name:             "same level with size smaller than remaining shows error and keeps stored values",
			form:             url.Values{"name": {"Versuch"}, "brand": {"Marke"}, "fill_level": {"low"}, "size_ml": {"10"}},
			wantStatus:       http.StatusOK,
			wantError:        perfume.ErrRemainingInvalid.Error(),
			wantLevel:        "low",
			wantRemaining:    15,
			wantHasRemaining: true,
		},
		{
			name:             "same level with empty size shows error and keeps stored values",
			form:             url.Values{"name": {"Versuch"}, "brand": {"Marke"}, "fill_level": {"low"}, "size_ml": {""}},
			wantStatus:       http.StatusOK,
			wantError:        perfume.ErrRemainingNeedsSize.Error(),
			wantLevel:        "low",
			wantRemaining:    15,
			wantHasRemaining: true,
		},
		{
			name:             "different level with smaller size clears remaining and saves",
			form:             url.Values{"name": {"Start"}, "brand": {"Marke"}, "fill_level": {"half"}, "size_ml": {"10"}},
			wantStatus:       http.StatusSeeOther,
			wantLevel:        "half",
			wantHasRemaining: false,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := newTestServer(t)
			cookie := signUp(t, server)
			path := createPerfume(t, server, cookie, url.Values{"name": {"Start"}, "brand": {"Marke"}, "size_ml": {"100"}})
			if resp := postAs(t, server, path+"/fill-level", url.Values{"remaining_ml": {"15"}}, cookie); resp.Code != http.StatusSeeOther {
				t.Fatalf("setup remaining_ml: got status %d", resp.Code)
			}

			response := postAs(t, server, path, testCase.form, cookie)
			if response.Code != testCase.wantStatus {
				t.Fatalf("got status %d, want %d", response.Code, testCase.wantStatus)
			}
			if testCase.wantError != "" {
				body := response.Body.String()
				if !strings.Contains(body, testCase.wantError) || !strings.Contains(body, `value="Versuch"`) {
					t.Errorf("got body without %q or submitted input preserved: %q", testCase.wantError, body)
				}
			}
			assertStoredFillAndRemaining(t, server, 1, testCase.wantLevel, testCase.wantRemaining, testCase.wantHasRemaining)
		})
	}
}
