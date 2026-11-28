package perfume

import (
	"slices"
	"testing"
)

func TestNoteLinkURL(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{name: "Bergamotte", want: "https://www.parfumo.de/Duftnote/Bergamotte"},
		{name: "  cedarwood ", want: "https://www.parfumo.de/Duftnote/Zedernholz"},
		{name: "Grüner Tee", want: "https://www.parfumo.de/Duftnote/Gruener_Tee"},
		{name: "Fantasienote", want: "https://de.wikipedia.org/w/index.php?search=Fantasienote"},
		{name: "Grüne Feige", want: "https://de.wikipedia.org/w/index.php?search=Gr%C3%BCne+Feige"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := NoteLinkURL(testCase.name); got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestNoteParfumoPagesUseKnownSlugs(t *testing.T) {
	slugs := NoteImageSlugs()

	for slug := range noteParfumoPages {
		if !slices.Contains(slugs, slug) {
			t.Errorf("got unknown slug %q, want one of NoteImageSlugs()", slug)
		}
	}
}
