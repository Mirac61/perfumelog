package perfume_test

import (
	"perfumelog/internal/perfume"
	"slices"
	"testing"
)

func TestDirectionLabels(t *testing.T) {
	cases := []struct {
		direction perfume.Direction
		wantLabel string
	}{
		{perfume.DirectionCitrusFresh, "zitrisch, frisch"},
		{perfume.DirectionAquatic, "aquatisch"},
		{perfume.DirectionGreenAromatic, "grün, aromatisch"},
		{perfume.DirectionFloral, "blumig"},
		{perfume.DirectionFruity, "fruchtig"},
		{perfume.DirectionWoody, "holzig"},
		{perfume.DirectionSpicy, "würzig"},
		{perfume.DirectionSweetGourmand, "süß, Gourmand"},
		{perfume.DirectionAmber, "Amber, orientalisch"},
		{perfume.DirectionLeather, "ledrig"},
		{perfume.DirectionSmoky, "rauchig"},
		{perfume.DirectionOud, "Oud"},
		{perfume.DirectionPowderyMusk, "pudrig, Moschus"},
	}

	for _, testCase := range cases {
		t.Run(string(testCase.direction), func(t *testing.T) {
			if got := testCase.direction.Label(); got != testCase.wantLabel {
				t.Errorf("got %q, want %q", got, testCase.wantLabel)
			}
		})
	}
}

func TestDirectionsContainsAllDefined(t *testing.T) {
	all := perfume.Directions()
	if len(all) != 13 {
		t.Fatalf("got %d directions, want 13", len(all))
	}

	// Verify the four new directions are at the end as planned.
	newFour := all[9:]
	wantNewFour := []perfume.Direction{
		perfume.DirectionLeather,
		perfume.DirectionSmoky,
		perfume.DirectionOud,
		perfume.DirectionPowderyMusk,
	}
	if !slices.Equal(newFour, wantNewFour) {
		t.Errorf("got new four %v, want %v", newFour, wantNewFour)
	}
}
