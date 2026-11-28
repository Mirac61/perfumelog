package assets_test

import (
	"io/fs"
	"path"
	"perfumelog/internal/perfume"
	"perfumelog/ui/assets"
	"slices"
	"strings"
	"testing"
)

func allowedLicense(license string) bool {
	if strings.Contains(license, "NC") || strings.Contains(license, "ND") {
		return false
	}
	isFree := license == "CC0" || license == "Public domain"
	isAttribution := strings.HasPrefix(license, "CC BY ") || strings.HasPrefix(license, "CC BY-SA ")
	return isFree || isAttribution
}

func TestAllowedLicense(t *testing.T) {
	cases := map[string]bool{
		"CC0": true, "Public domain": true, "CC BY 2.0": true, "CC BY-SA 4.0": true,
		"CC BY-NC 2.0": false, "CC BY-ND 4.0": false, "CC BY-NC-SA 3.0": false, "GFDL": false, "": false,
	}

	for license, want := range cases {
		t.Run(license, func(t *testing.T) {
			if got := allowedLicense(license); got != want {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func noteCredits(t *testing.T) []assets.NoteCredit {
	t.Helper()
	credits, err := assets.NoteCredits()
	if err != nil {
		t.Fatalf("credits: %v", err)
	}
	return credits
}

func TestEveryNotePhotoHasExactlyOneCredit(t *testing.T) {
	photos, err := fs.Glob(assets.Files, "notes/*.jpg")
	if err != nil {
		t.Fatalf("photos: %v", err)
	}
	if len(photos) < 200 {
		t.Errorf("got %d note photos, want at least 200", len(photos))
	}
	var photoSlugs []string
	for _, photo := range photos {
		photoSlugs = append(photoSlugs, strings.TrimSuffix(path.Base(photo), ".jpg"))
	}
	var creditSlugs []string
	for _, credit := range noteCredits(t) {
		creditSlugs = append(creditSlugs, credit.Slug)
	}

	slices.Sort(photoSlugs)
	slices.Sort(creditSlugs)
	if !slices.Equal(photoSlugs, creditSlugs) {
		t.Errorf("got credits for %v, want exactly one for each of %v", creditSlugs, photoSlugs)
	}
	knownSlugs := perfume.NoteImageSlugs()
	slices.Sort(knownSlugs)
	if !slices.Equal(knownSlugs, photoSlugs) {
		t.Errorf("got note photos for %v, want every known note in %v", photoSlugs, knownSlugs)
	}
}

func TestEveryNoteCreditIsCompleteAndFree(t *testing.T) {
	known := perfume.NoteImageSlugs()

	for _, credit := range noteCredits(t) {
		t.Run(credit.Slug, func(t *testing.T) {
			if !slices.Contains(known, credit.Slug) {
				t.Errorf("got slug %q, want one from the note table", credit.Slug)
			}
			if !allowedLicense(credit.License) {
				t.Errorf("got license %q, want a free one without NC and ND", credit.License)
			}
			if slices.Contains([]string{credit.Title, credit.Author, credit.SourceURL, credit.Changes}, "") {
				t.Errorf("got %+v, want title, author, source and changes", credit)
			}
		})
	}
}
