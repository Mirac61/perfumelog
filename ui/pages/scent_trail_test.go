package pages

import (
	"perfumelog/internal/perfume"
	"strings"
	"testing"
)

func TestScentTrailCarriesNoDirectionColor(t *testing.T) {
	item := withDirections(perfume.Perfume{Notes: []perfume.Note{{Layer: perfume.LayerTop, Name: "Bergamotte"}}}, perfume.DirectionWoody)

	html := render(t, scentTrail(item))

	if strings.Contains(html, "bg-direction-") {
		t.Errorf("got %q, want no direction color next to the notes", html)
	}
}

func TestScentTrailPyramidLayersAndUnsorted(t *testing.T) {
	t.Run("pyramid layers get symbols and note headings", func(t *testing.T) {
		item := perfume.Perfume{
			Notes: []perfume.Note{
				{Layer: perfume.LayerTop, Name: "Bergamotte"},
				{Layer: perfume.LayerHeart, Name: "Rose"},
				{Layer: perfume.LayerBase, Name: "Zeder"},
			},
		}

		html := render(t, scentTrail(item))

		for _, part := range []string{
			`data-pyramid="top"`, "Kopfnote",
			`data-pyramid="heart"`, "Herznote",
			`data-pyramid="base"`, "Basisnote",
			"<svg",
		} {
			if !strings.Contains(html, part) {
				t.Errorf("got %q, want %q in it", html, part)
			}
		}
	})

	t.Run("unsorted notes render without pyramid symbol", func(t *testing.T) {
		item := perfume.Perfume{
			Notes: []perfume.Note{{Layer: perfume.LayerUnsorted, Name: "Bergamotte"}},
		}

		html := render(t, scentTrail(item))

		if !strings.Contains(html, "Noten") {
			t.Errorf("got %q, want heading Noten", html)
		}
		if strings.Contains(html, "data-pyramid") || strings.Contains(html, "<svg") {
			t.Errorf("got pyramid icon in %q, want none for unsorted notes", html)
		}
	})
}
