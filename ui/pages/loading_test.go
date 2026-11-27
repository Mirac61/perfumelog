package pages

import (
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"strings"
	"testing"
)

func TestSearchPageCarriesLoadingStates(t *testing.T) {
	data := SearchData{
		Lookup:   LookupData{Query: "khamrah", Notice: "Hinweis"},
		Searched: perfume.SourceScento,
		Total:    1,
		Hits:     []LookupHit{{ResultID: "1-0", Candidate: source.Candidate{Name: "Khamrah", Brand: "Lattafa"}}},
	}
	var page strings.Builder
	if err := Search(data).Render(t.Context(), &page); err != nil {
		t.Fatalf("render search page: %v", err)
	}

	cases := []struct{ name, want string }{
		{name: "script", want: `src="/assets/js/loading.js"`},
		{name: "photo fit script", want: `src="/assets/js/photo-fit.js"`},
		{name: "page bar", want: `data-page-progress`},
		{name: "page announcement", want: `data-page-status`},
		{name: "page skeleton", want: `data-page-skeleton`},
		{name: "form is marked", want: `data-lookup-form`},
		{name: "placeholders start hidden", want: `data-searching hidden`},
		{name: "announcement", want: `data-searching-status`},
		{name: "hit is marked", want: `data-hit`},
		{name: "hit text starts hidden", want: `data-hit-loading hidden`},
		{name: "old notice gives way", want: `role="status" data-old-answer`},
		{name: "old results give way", want: `class="space-y-4" data-old-answer`},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if !strings.Contains(page.String(), testCase.want) {
				t.Errorf("got page without %q, want it", testCase.want)
			}
		})
	}
}
