package perfume

import (
	"slices"
	"testing"
)

func TestNoteDirectionsCoverAllImageSlugs(t *testing.T) {
	knownSlugs := NoteImageSlugs()

	for _, slug := range knownSlugs {
		if _, ok := noteDirections[slug]; !ok {
			t.Errorf("got no direction for slug %q, want one", slug)
		}
	}

	for slug := range noteDirections {
		if !slices.Contains(knownSlugs, slug) {
			t.Errorf("got unknown slug %q in noteDirections, want only NoteImageSlugs()", slug)
		}
	}
}
