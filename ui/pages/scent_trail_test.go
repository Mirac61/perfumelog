package pages

import (
	"perfumelog/internal/perfume"
	"strings"
	"testing"
)

func TestScentTrailTakesTheColorOfTheMainDirection(t *testing.T) {
	notes := []perfume.Note{
		{Layer: perfume.LayerTop, Name: "Bergamotte"},
		{Layer: perfume.LayerHeart, Name: "Rose"},
		{Layer: perfume.LayerBase, Name: "Zeder"},
	}

	cases := []struct {
		name     string
		item     perfume.Perfume
		color    string
		unwanted string
	}{
		{name: "woody", item: withDirections(perfume.Perfume{Notes: notes}, perfume.DirectionWoody), color: "bg-direction-woody", unwanted: "bg-foreground"},
		{name: "without direction", item: perfume.Perfume{Notes: notes}, color: "bg-foreground", unwanted: "bg-direction-"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			html := render(t, scentTrail(testCase.item))

			for _, strength := range []string{"opacity-35", "opacity-65", "opacity-100"} {
				if !strings.Contains(html, testCase.color+" "+strength) {
					t.Errorf("got %q, want a bar with %q and %q", html, testCase.color, strength)
				}
			}
			if strings.Contains(html, testCase.unwanted) {
				t.Errorf("got %q, want no %q", html, testCase.unwanted)
			}
		})
	}
}
