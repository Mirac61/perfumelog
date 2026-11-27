package pages

import (
	"perfumelog/internal/perfume"
	"regexp"
	"strings"
	"testing"
)

func TestFormFoldsRareFieldsAwayUntilTheyHaveAValue(t *testing.T) {
	cases := []struct {
		name string
		data PerfumeFormData
		open string
	}{
		{name: "empty form", data: PerfumeFormData{}},
		{name: "untouched sliders", data: PerfumeFormData{ListedSillage: "0", ListedLongevity: "0"}},
		{name: "unsorted notes", data: PerfumeFormData{NotesList: "Oud"}, open: "unsorted-notes"},
		{name: "main direction", data: PerfumeFormData{MainDirection: perfume.DirectionWoody}, open: "main-direction"},
		{name: "listed sillage", data: PerfumeFormData{ListedSillage: "3"}, open: "listed-scales"},
		{name: "listed longevity", data: PerfumeFormData{ListedLongevity: "4"}, open: "listed-scales"},
		{name: "dupe name", data: PerfumeFormData{DupeOfName: "Paragon"}, open: "dupe"},
		{name: "dupe brand", data: PerfumeFormData{DupeOfBrand: "Initio"}, open: "dupe"},
		{name: "personal note", data: PerfumeFormData{PersonalNote: "Geschenk"}, open: "note-and-link"},
		{name: "link", data: PerfumeFormData{ReferenceURL: "https://example.com"}, open: "note-and-link"},
	}

	sections := []string{"unsorted-notes", "main-direction", "listed-scales", "dupe", "note-and-link"}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			html := render(t, PerfumeForm(testCase.data))

			for _, section := range sections {
				tag := regexp.MustCompile(`<details id="` + section + `"[^>]*>`).FindString(html)
				if tag == "" {
					t.Fatalf("got no section %q", section)
				}
				wantOpen := section == testCase.open
				if gotOpen := strings.Contains(tag, " open"); gotOpen != wantOpen {
					t.Errorf("got section %q open %v, want %v", section, gotOpen, wantOpen)
				}
			}
		})
	}
}
