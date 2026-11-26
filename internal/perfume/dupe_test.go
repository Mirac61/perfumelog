package perfume

import (
	"errors"
	"slices"
	"testing"
)

func TestOriginalOf(t *testing.T) {
	paragon := Perfume{ID: 1, Name: "Paragon", Brand: "Initio"}
	otherParagon := Perfume{ID: 2, Name: "Paragon", Brand: "Andere"}

	cases := []struct {
		name   string
		item   Perfume
		owned  []Perfume
		wantID int64
	}{
		{name: "any case and spaces", item: Perfume{ID: 9, DupeOfName: "  paragon ", DupeOfBrand: "INITIO"}, owned: []Perfume{paragon}, wantID: 1},
		{name: "without brand and unique", item: Perfume{ID: 9, DupeOfName: "Paragon"}, owned: []Perfume{paragon}, wantID: 1},
		{name: "without brand and two of that name", item: Perfume{ID: 9, DupeOfName: "Paragon"}, owned: []Perfume{paragon, otherParagon}},
		{name: "brand picks the right one", item: Perfume{ID: 9, DupeOfName: "Paragon", DupeOfBrand: "Andere"}, owned: []Perfume{paragon, otherParagon}, wantID: 2},
		{name: "other brand matches nothing", item: Perfume{ID: 9, DupeOfName: "Paragon", DupeOfBrand: "Dritte"}, owned: []Perfume{paragon}},
		{name: "never the perfume itself", item: Perfume{ID: 1, Name: "Paragon", DupeOfName: "Paragon"}, owned: []Perfume{paragon}},
		{name: "no dupe name matches nothing", item: Perfume{ID: 9}, owned: []Perfume{{ID: 3}}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			original, found := OriginalOf(testCase.item, testCase.owned)
			if original.ID != testCase.wantID || found != (testCase.wantID != 0) {
				t.Errorf("got original %d (%v), want %d", original.ID, found, testCase.wantID)
			}
		})
	}
}

func TestDupesOf(t *testing.T) {
	paragon := Perfume{ID: 1, Name: "Paragon", Brand: "Initio"}
	owned := []Perfume{
		paragon,
		{ID: 2, Name: "Vintage Radio", DupeOfName: "Paragon"},
		{ID: 3, Name: "Zweitklon", DupeOfName: "paragon", DupeOfBrand: "Initio"},
		{ID: 4, Name: "Anderes", DupeOfName: "Aventus"},
		{ID: 5, Name: "Paragon", Brand: "Andere"},
		{ID: 6, Name: "Fremdklon", DupeOfName: "Paragon", DupeOfBrand: "Andere"},
	}

	var got []int64
	for _, dupe := range DupesOf(paragon, owned) {
		got = append(got, dupe.ID)
	}

	// Number 2 names no brand and two perfumes are called Paragon, so it belongs to neither.
	if want := []int64{3}; !slices.Equal(got, want) {
		t.Errorf("got dupes %v, want %v", got, want)
	}
}

func TestValidateDupe(t *testing.T) {
	cases := []struct {
		name  string
		dupe  string
		brand string
		want  error
	}{
		{name: "no dupe"},
		{name: "name only", dupe: "Paragon"},
		{name: "name and brand", dupe: "Paragon", brand: "Initio"},
		{name: "brand without name", brand: "Initio", want: ErrDupeNameRequired},
		{name: "of itself", dupe: " vintage radio ", brand: "LATTAFA", want: ErrDupeOfItself},
		{name: "same name of another brand", dupe: "Vintage Radio", brand: "Initio"},
		{name: "same name without brand", dupe: "Vintage Radio"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			item := Perfume{Name: "Vintage Radio", Brand: "Lattafa", DupeOfName: testCase.dupe, DupeOfBrand: testCase.brand}
			if got := item.Validate(); !errors.Is(got, testCase.want) {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSearchFindsADupeThroughItsOriginal(t *testing.T) {
	item := Perfume{Name: "Vintage Radio", DupeOfName: "Paragon", DupeOfBrand: "Initio"}

	for _, query := range []string{"paragon", "initio"} {
		t.Run(query, func(t *testing.T) {
			if !(Filter{Query: query}).Matches(item) {
				t.Errorf("got no match for %q, want the dupe found", query)
			}
		})
	}
}
