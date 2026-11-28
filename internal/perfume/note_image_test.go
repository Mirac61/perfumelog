package perfume

import (
	"slices"
	"testing"
)

func TestNoteImageSlug(t *testing.T) {
	cases := []struct {
		name  string
		slug  string
		known bool
	}{
		{name: "  bergamot ", slug: "bergamot", known: true},
		{name: "Bergamotte", slug: "bergamot", known: true},
		{name: "BERGAMOT", slug: "bergamot", known: true},
		{name: "Rosmarin", slug: "rosemary", known: true},
		{name: "Pink Pepper", slug: "pink-pepper", known: true},
		{name: "schwarzer   pfeffer", slug: "black-pepper", known: true},
		{name: "Tonkabohne", slug: "tonka", known: true},
		{name: "ORANGENBLÜTE", slug: "orange-blossom", known: true},
		{name: "Bourbon Vanilla", slug: "vanilla", known: true},
		{name: "Virginia Cedar", slug: "cedar", known: true},
		{name: "White Musk", slug: "musk", known: true},
		{name: "Olibanum", slug: "incense", known: true},
		{name: "Schwarzkirsche", slug: "cherry", known: true},
		{name: "Black Cherry", slug: "cherry", known: true},
		{name: "Amarenakirsche", slug: "cherry", known: true},
		{name: "Zedernholz", slug: "cedar", known: true},
		{name: "Moschus", slug: "musk", known: true},
		{name: "Kardamom", slug: "cardamom", known: true},
		{name: "Rosenholz", slug: "rosewood", known: true},
		{name: ""},
		{name: "Fantasienote"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			slug, known := NoteImageSlug(testCase.name)
			if slug != testCase.slug || known != testCase.known {
				t.Errorf("got %q (%v), want %q (%v)", slug, known, testCase.slug, testCase.known)
			}
		})
	}
}

func TestNoteKey(t *testing.T) {
	if got, want := NoteKey("Bergamotte"), NoteKey("  BERGAMOT "); got != want {
		t.Errorf("got keys %q and %q, want equal aliases", got, want)
	}
	if got, want := NoteKey("  Eigene  Note "), "name:eigene note"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if NoteKey("Rose") == NoteKey("Rosmarin") {
		t.Error("got equal keys for Rose and Rosmarin, want different notes")
	}
}

func TestNoAliasAndNoSlugIsListedTwice(t *testing.T) {
	seen := map[string]string{}
	for _, image := range noteImages {
		for _, alias := range image.aliases {
			key := normalizeNoteName(alias)
			if other, taken := seen[key]; taken {
				t.Errorf("got alias %q for %q and %q, want it once", alias, other, image.slug)
			}
			seen[key] = image.slug
		}
	}

	slugs := NoteImageSlugs()
	sorted := slices.Clone(slugs)
	slices.Sort(sorted)
	if unique := slices.Compact(sorted); len(unique) != len(slugs) {
		t.Errorf("got %d different slugs, want %d", len(unique), len(slugs))
	}
}
