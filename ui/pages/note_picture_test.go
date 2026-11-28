package pages

import (
	"perfumelog/internal/perfume"
	"strings"
	"testing"
	"testing/fstest"
)

func TestNoteImagePath(t *testing.T) {
	files := fstest.MapFS{"notes/bergamot.jpg": &fstest.MapFile{}}

	cases := []struct {
		name  string
		note  string
		path  string
		found bool
	}{
		{name: "photo exists", note: "Bergamotte", path: "/assets/notes/bergamot.jpg", found: true},
		{name: "known note without photo", note: "Rose"},
		{name: "unknown note", note: "Fantasienote"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			path, found := noteImagePath(files, testCase.note)
			if path != testCase.path || found != testCase.found {
				t.Errorf("got %q (%v), want %q (%v)", path, found, testCase.path, testCase.found)
			}
		})
	}
}

func TestNotePictureFallsBackToTheFirstLetter(t *testing.T) {
	html := render(t, notePicture("fantasienote"))

	for _, part := range []string{`aria-hidden="true"`, ">F</span>", "rounded-full"} {
		if !strings.Contains(html, part) {
			t.Errorf("got %q, want %q in it", html, part)
		}
	}
	if strings.Contains(html, "<img") {
		t.Errorf("got %q, want no picture", html)
	}
}

func TestScentTrailListsEveryNoteWithItsOwnPicture(t *testing.T) {
	html := render(t, scentTrail(perfume.Perfume{Notes: []perfume.Note{
		{Layer: perfume.LayerTop, Name: "Fantasienote"},
		{Layer: perfume.LayerTop, Name: "Zweite Note"},
	}}, true))

	if got := strings.Count(html, "<li"); got != 2 {
		t.Errorf("got %d list entries, want 2", got)
	}
	if strings.Contains(html, "Fantasienote, Zweite Note") {
		t.Errorf("got one line with commas, want one entry per note")
	}
}
