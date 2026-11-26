package pages

import (
	"regexp"
	"strings"
	"testing"
)

func TestRatingsAreTappableSingleChoiceChips(t *testing.T) {
	html := render(t, PerfumeForm(PerfumeFormData{OwnSillage: "3", Liking: "5"}))

	cases := []struct {
		field   string
		checked string
	}{
		{field: "listed_sillage", checked: ""},
		{field: "own_sillage", checked: "3"},
		{field: "listed_longevity", checked: ""},
		{field: "own_longevity", checked: ""},
		{field: "liking", checked: "5"},
	}

	for _, testCase := range cases {
		t.Run(testCase.field, func(t *testing.T) {
			if strings.Contains(html, `<select id="`+testCase.field+`"`) {
				t.Errorf("got a select list, want chips")
			}

			radios := regexp.MustCompile(`<input type="radio"[^>]*name="`+testCase.field+`"[^>]*>`).FindAllString(html, -1)
			if len(radios) != 6 {
				t.Fatalf("got %d choices, want 5 levels and one for open", len(radios))
			}

			checked := checkedOnly(radios)
			if len(checked) != 1 || !strings.Contains(checked[0], `value="`+testCase.checked+`"`) {
				t.Errorf("got checked %v, want only value %q", checked, testCase.checked)
			}
		})
	}
}

func checkedOnly(inputs []string) []string {
	var checked []string
	for _, input := range inputs {
		if strings.Contains(input, " checked") {
			checked = append(checked, input)
		}
	}
	return checked
}

func TestDetailAfterSavingOffersTheNextPerfume(t *testing.T) {
	cases := []struct {
		name      string
		justSaved bool
	}{
		{name: "just saved", justSaved: true},
		{name: "opened later"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			html := render(t, PerfumeDetail(PerfumeDetailData{JustSaved: testCase.justSaved}))
			if got := strings.Contains(html, "Nächstes hinzufügen"); got != testCase.justSaved {
				t.Errorf("got offer %v, want %v", got, testCase.justSaved)
			}
		})
	}
}
