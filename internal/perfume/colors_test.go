package perfume_test

import (
	"perfumelog/internal/perfume"
	"slices"
	"testing"
)

func directionTags(directions ...perfume.Direction) []perfume.Tag {
	var tags []perfume.Tag
	for _, direction := range directions {
		tags = append(tags, perfume.Tag{Kind: perfume.TagKindDirection, Value: string(direction)})
	}
	return tags
}

func TestColorDirections(t *testing.T) {
	woodyAndCitrus := directionTags(perfume.DirectionWoody, perfume.DirectionCitrusFresh)

	cases := []struct {
		name string
		item perfume.Perfume
		want []perfume.Direction
	}{
		{name: "no direction", item: perfume.Perfume{}},
		{
			name: "without a choice the list order decides",
			item: perfume.Perfume{Tags: woodyAndCitrus},
			want: []perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionWoody},
		},
		{
			name: "chosen direction comes first",
			item: perfume.Perfume{Tags: woodyAndCitrus, MainDirection: perfume.DirectionWoody},
			want: []perfume.Direction{perfume.DirectionWoody, perfume.DirectionCitrusFresh},
		},
		{
			name: "choice that is not tagged is ignored",
			item: perfume.Perfume{Tags: woodyAndCitrus, MainDirection: perfume.DirectionFloral},
			want: []perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionWoody},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.item.ColorDirections(); !slices.Equal(got, testCase.want) {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}
