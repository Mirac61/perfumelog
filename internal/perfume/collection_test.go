package perfume

import (
	"slices"
	"testing"
)

func sample(name string, fill FillLevel, directions ...Direction) Perfume {
	item := Perfume{Name: name, Brand: "Marke " + name, FillLevel: fill}
	for _, direction := range directions {
		item.Tags = append(item.Tags, Tag{Kind: TagKindDirection, Value: string(direction)})
	}
	return item
}

func TestFilterMatches(t *testing.T) {
	item := sample("Terre", FillLevelLow, DirectionWoody)
	item.Brand = "Hermès"
	item.Notes = []Note{{Layer: LayerBase, Name: "Vetiver"}}

	cases := []struct {
		name   string
		filter Filter
		want   bool
	}{
		{name: "no filter", want: true},
		{name: "name in any case", filter: Filter{Query: "TERR"}, want: true},
		{name: "brand with accent", filter: Filter{Query: "hermès"}, want: true},
		{name: "note", filter: Filter{Query: "veti"}, want: true},
		{name: "surrounding spaces", filter: Filter{Query: "  vetiver "}, want: true},
		{name: "unknown text", filter: Filter{Query: "rose"}},
		{name: "direction it has", filter: Filter{Direction: DirectionWoody}, want: true},
		{name: "direction it lacks", filter: Filter{Direction: DirectionFloral}},
		{name: "its fill level", filter: Filter{Fill: FillLevelLow}, want: true},
		{name: "other fill level", filter: Filter{Fill: FillLevelFull}},
		{name: "all three must hold", filter: Filter{Query: "terre", Direction: DirectionWoody, Fill: FillLevelFull}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.filter.Matches(item); got != testCase.want {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSummarizeLeavesEmptyBottlesOutOfTheTotals(t *testing.T) {
	summary := Summarize([]Perfume{
		sample("A", FillLevelFull, DirectionWoody, DirectionSpicy),
		sample("B", FillLevelLow, DirectionWoody),
		sample("C", FillLevelEmpty, DirectionFloral, DirectionWoody),
	})

	if summary.Total != 2 {
		t.Errorf("got total %d, want 2", summary.Total)
	}
	if summary.Low != 1 {
		t.Errorf("got low %d, want 1", summary.Low)
	}
	want := []DirectionCount{{Direction: DirectionWoody, Count: 2}, {Direction: DirectionSpicy, Count: 1}}
	if !slices.Equal(summary.PerDirection, want) {
		t.Errorf("got %v, want %v", summary.PerDirection, want)
	}
}

func TestSortPerfumes(t *testing.T) {
	liked := func(value int) *int { return &value }
	remaining := func(value int) *int { return &value }

	items := []Perfume{
		{ID: 1, Name: "Zeder", Brand: "Alpha", FillLevel: FillLevelFull, Liking: liked(3)},
		{ID: 2, Name: "Amber", Brand: "Zeta", FillLevel: FillLevelLow, RemainingML: remaining(8), Liking: liked(5)},
		{ID: 3, Name: "Bergamotte", Brand: "Beta", FillLevel: FillLevelEmpty},
	}

	cases := []struct {
		order SortOrder
		want  []string
	}{
		{order: SortByName, want: []string{"Amber", "Bergamotte", "Zeder"}},
		{order: SortByBrand, want: []string{"Zeder", "Bergamotte", "Amber"}},
		{order: SortByNewest, want: []string{"Bergamotte", "Amber", "Zeder"}},
		{order: SortByLiking, want: []string{"Amber", "Zeder", "Bergamotte"}},
		{order: SortByStock, want: []string{"Amber", "Zeder", "Bergamotte"}},
	}

	for _, testCase := range cases {
		t.Run(string(testCase.order), func(t *testing.T) {
			cloned := slices.Clone(items)
			SortPerfumes(cloned, testCase.order)

			var got []string
			for _, item := range cloned {
				got = append(got, item.Name)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}
