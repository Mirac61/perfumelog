package pages

import (
	"perfumelog/internal/perfume"
	"strings"
	"testing"
)

func TestCollectionShowsPerfumeTiles(t *testing.T) {
	cases := []struct {
		name     string
		perfume  perfume.Perfume
		want     []string
		unwanted []string
	}{
		{
			name:     "first photo as preview",
			perfume:  perfume.Perfume{ID: 7, Name: "Testduft", Photos: []perfume.Photo{{ID: 3}, {ID: 4}}},
			want:     []string{`href="/perfumes/7"`, `src="/photos/3?size=thumb"`, "Testduft"},
			unwanted: []string{"/photos/4"},
		},
		{
			name:     "initials on the calm field without photo and direction",
			perfume:  perfume.Perfume{ID: 7, Name: "Testduft"},
			want:     []string{"bg-muted", ">T<"},
			unwanted: []string{"<img", "bg-direction-"},
		},
		{
			name: "scent directions in the bar without coloring the field",
			perfume: perfume.Perfume{Tags: []perfume.Tag{
				{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)},
				{Kind: perfume.TagKindSeason, Value: string(perfume.SeasonWinter)},
			}},
			want:     []string{"relative overflow-hidden bg-muted", `flex-1 bg-direction-woody`, "holzig"},
			unwanted: []string{"relative overflow-hidden bg-direction-woody", "Winter"},
		},
		{
			name:    "dupe",
			perfume: perfume.Perfume{DupeOfName: "Paragon"},
			want:    []string{"Dupe von Paragon"},
		},
		{
			name:    "empty bottle",
			perfume: perfume.Perfume{FillLevel: perfume.FillLevelEmpty},
			want:    []string{">leer<"},
		},
		{
			name:    "decant that is almost empty",
			perfume: perfume.Perfume{BottleKind: perfume.BottleKindDecant, FillLevel: perfume.FillLevelLow},
			want:    []string{"Abfüllung · fast leer"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			html := render(t, Collection(CollectionData{Shown: []perfume.Perfume{testCase.perfume}}))

			for _, part := range testCase.want {
				if !strings.Contains(html, part) {
					t.Errorf("got no %q, want it on the tile", part)
				}
			}
			for _, part := range testCase.unwanted {
				if strings.Contains(html, part) {
					t.Errorf("got %q, want it left out", part)
				}
			}
		})
	}
}
