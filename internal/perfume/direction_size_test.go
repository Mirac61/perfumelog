package perfume_test

import (
	"perfumelog/internal/perfume"
	"slices"
	"testing"
)

func TestDirectionSizes(t *testing.T) {
	cases := []struct {
		name string
		item perfume.Perfume
		want []perfume.DirectionSize
	}{
		{
			name: "sizes follow the notes",
			item: perfume.Perfume{
				MainDirection: perfume.DirectionCitrusFresh,
				Tags:          directionTags(perfume.DirectionCitrusFresh, perfume.DirectionWoody, perfume.DirectionFloral),
				Notes: []perfume.Note{
					{Layer: perfume.LayerTop, Name: "Bergamotte"},
					{Layer: perfume.LayerTop, Name: "Zitrone"},
					{Layer: perfume.LayerTop, Name: "Grapefruit"},
					{Layer: perfume.LayerHeart, Name: "Rose"},
					{Layer: perfume.LayerBase, Name: "Vanille"},
					{Layer: perfume.LayerBase, Name: "Zeder"},
				},
			},
			want: []perfume.DirectionSize{
				{Direction: perfume.DirectionCitrusFresh, Size: 3},
				{Direction: perfume.DirectionFloral, Size: 2},
				{Direction: perfume.DirectionWoody, Size: 1},
			},
		},
		{
			name: "only citrus notes",
			item: perfume.Perfume{
				MainDirection: perfume.DirectionCitrusFresh,
				Tags:          directionTags(perfume.DirectionCitrusFresh, perfume.DirectionWoody),
				Notes: []perfume.Note{
					{Layer: perfume.LayerTop, Name: "Lemon"},
					{Layer: perfume.LayerTop, Name: "Orange"},
				},
			},
			want: []perfume.DirectionSize{
				{Direction: perfume.DirectionCitrusFresh, Size: 3},
				{Direction: perfume.DirectionWoody, Size: 1},
			},
		},
		{
			name: "unknown notes",
			item: perfume.Perfume{
				MainDirection: perfume.DirectionWoody,
				Tags:          directionTags(perfume.DirectionWoody, perfume.DirectionSpicy),
				Notes:         []perfume.Note{{Layer: perfume.LayerBase, Name: "Sternenstaub"}},
			},
			want: []perfume.DirectionSize{
				{Direction: perfume.DirectionWoody, Size: 3},
				{Direction: perfume.DirectionSpicy, Size: 2},
			},
		},
		{
			name: "no notes",
			item: perfume.Perfume{
				MainDirection: perfume.DirectionWoody,
				Tags:          directionTags(perfume.DirectionWoody, perfume.DirectionSpicy),
			},
			want: []perfume.DirectionSize{
				{Direction: perfume.DirectionWoody, Size: 3},
				{Direction: perfume.DirectionSpicy, Size: 2},
			},
		},
		{
			name: "main without a matching note stays big",
			item: perfume.Perfume{
				MainDirection: perfume.DirectionWoody,
				Tags:          directionTags(perfume.DirectionWoody, perfume.DirectionCitrusFresh),
				Notes:         []perfume.Note{{Layer: perfume.LayerTop, Name: "Bergamotte"}},
			},
			want: []perfume.DirectionSize{
				{Direction: perfume.DirectionWoody, Size: 3},
				{Direction: perfume.DirectionCitrusFresh, Size: 3},
			},
		},
		{
			name: "no direction",
			item: perfume.Perfume{
				Notes: []perfume.Note{{Layer: perfume.LayerTop, Name: "Bergamotte"}},
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.item.DirectionSizes(); !slices.Equal(got, testCase.want) {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}
