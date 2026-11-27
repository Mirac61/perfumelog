package web

import (
	"perfumelog/internal/source"
	"perfumelog/ui/pages"
	"slices"
	"testing"
)

func TestShownHits(t *testing.T) {
	hits := []source.Candidate{
		{Name: "b", Brand: "Zeta", Reference: "ref"},
		{Name: "A", Brand: "beta"},
		{Name: "c", Brand: "Alpha", Reference: "ref"},
	}

	cases := []struct {
		name        string
		order       pages.HitOrder
		onlyDetails bool
		want        []int
	}{
		{name: "as the source sent them", order: pages.HitOrderSource, want: []int{0, 1, 2}},
		{name: "by name", order: pages.HitOrderName, want: []int{1, 0, 2}},
		{name: "by brand", order: pages.HitOrderBrand, want: []int{2, 1, 0}},
		{name: "by name, only with details", order: pages.HitOrderName, onlyDetails: true, want: []int{0, 2}},
		{name: "unknown order", order: "x", want: []int{0, 1, 2}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := shownHits(hits, testCase.order, testCase.onlyDetails); !slices.Equal(got, testCase.want) {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestShownHitsOrdersEqualBrandsByName(t *testing.T) {
	hits := []source.Candidate{{Name: "Zeder", Brand: "Haus"}, {Name: "amber", Brand: "haus"}}

	if got, want := shownHits(hits, pages.HitOrderBrand, false), []int{1, 0}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
