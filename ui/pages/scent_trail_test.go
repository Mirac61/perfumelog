package pages

import (
	"perfumelog/internal/perfume"
	"perfumelog/internal/recommend"
	"strings"
	"testing"
)

func TestScentTrailCarriesNoDirectionColor(t *testing.T) {
	item := withDirections(perfume.Perfume{Notes: []perfume.Note{{Layer: perfume.LayerTop, Name: "Bergamotte"}}}, perfume.DirectionWoody)

	html := render(t, scentTrail(item, true))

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

		html := render(t, scentTrail(item, true))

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

		html := render(t, scentTrail(item, true))

		if !strings.Contains(html, "Noten") {
			t.Errorf("got %q, want heading Noten", html)
		}
		if strings.Contains(html, "data-pyramid") || strings.Contains(html, "<svg") {
			t.Errorf("got pyramid icon in %q, want none for unsorted notes", html)
		}
	})
}

func TestScentTrailLinksNotesToParfumo(t *testing.T) {
	item := perfume.Perfume{Notes: []perfume.Note{{Layer: perfume.LayerTop, Name: "Bergamotte"}}}

	linked := render(t, scentTrail(item, true))
	want := `href="https://www.parfumo.de/Duftnote/Bergamotte"`
	if !strings.Contains(linked, want) {
		t.Errorf("got %q, want %q in it", linked, want)
	}

	plain := render(t, scentTrail(item, false))
	if strings.Contains(plain, "parfumo.de") {
		t.Errorf("got a Parfumo link in %q, want none inside another link", plain)
	}
}

func TestHomeSuggestionsShowNotePicturesOnAllSlides(t *testing.T) {
	data := HomeData{
		Result: recommend.Result{
			Suggestions: []recommend.Suggestion{
				{Perfume: perfume.Perfume{ID: 1, Name: "Eins", Brand: "M", Notes: []perfume.Note{{Layer: perfume.LayerTop, Name: "Orange"}}}},
				{Perfume: perfume.Perfume{ID: 2, Name: "Zwei", Brand: "M", Notes: []perfume.Note{{Layer: perfume.LayerTop, Name: "Bergamotte"}}}},
			},
		},
	}

	html := render(t, suggestions(data))

	for _, want := range []string{`/assets/notes/orange.jpg`, `/assets/notes/bergamot.jpg`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want %q on home slides", html, want)
		}
	}
	if got := strings.Count(html, "Duftverlauf zeigen"); got != 2 {
		t.Errorf("got %d collapsed scent trails, want 2", got)
	}
}
