package pages

import (
	"perfumelog/internal/perfume"
	"regexp"
	"strings"
	"testing"
)

func TestPerfumePagesLinkBack(t *testing.T) {
	cases := []struct {
		name  string
		html  string
		href  string
		label string
	}{
		{name: "detail", html: render(t, PerfumeDetail(PerfumeDetailData{Perfume: perfume.Perfume{ID: 7}})), href: "/collection", label: "Zur Inventur"},
		{name: "new form", html: render(t, PerfumeForm(PerfumeFormData{})), href: "/collection", label: "Zur Inventur"},
		{name: "edit form", html: render(t, PerfumeForm(PerfumeFormData{ID: 7})), href: "/perfumes/7", label: "Zum Parfüm"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			pattern := `<a href="` + testCase.href + `"[^>]*data-back-link[^>]*>(?s:.*?)` + testCase.label + `\s*</a>`
			if !regexp.MustCompile(pattern).MatchString(testCase.html) {
				t.Errorf("got no back link, want %q to %s", testCase.label, testCase.href)
			}
		})
	}
}

func TestPerfumeDetailShowsThePerfumeBeforePhotoUpload(t *testing.T) {
	html := render(t, PerfumeDetail(PerfumeDetailData{Perfume: perfume.Perfume{
		ID:    7,
		Name:  "Testduft",
		Notes: []perfume.Note{{Layer: perfume.LayerTop, Name: "Bergamotte"}},
		Tags:  []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}},
	}}))

	order := []string{"<h1", "holzig", "Bergamotte", "Sillage und Haltbarkeit", `enctype="multipart/form-data"`, "Parfüm löschen"}

	previous := -1
	for _, part := range order {
		position := strings.Index(html, part)
		if position <= previous {
			t.Fatalf("got %q at position %d, want it after position %d", part, position, previous)
		}
		previous = position
	}
}

func TestPerfumeDetailAsksBeforeDeletingAPhoto(t *testing.T) {
	html := render(t, PerfumeDetail(PerfumeDetailData{Perfume: perfume.Perfume{ID: 7, Photos: []perfume.Photo{{ID: 3}, {ID: 4}}}}))

	// One dialog per photo and one for the perfume itself.
	if got := strings.Count(html, `data-slot="alert-dialog-trigger"`); got != 3 {
		t.Errorf("got %d dialog triggers, want 3", got)
	}

	for _, action := range []string{"/photos/3/delete", "/photos/4/delete"} {
		t.Run(action, func(t *testing.T) {
			before, _, found := strings.Cut(html, `action="`+action+`"`)
			if !found {
				t.Fatalf("got no delete form, want action %s", action)
			}
			lastOpened := strings.LastIndex(before, `data-slot="alert-dialog-content"`)
			lastTrigger := strings.LastIndex(before, `data-slot="alert-dialog-trigger"`)
			if lastOpened <= lastTrigger {
				t.Errorf("got delete form outside a dialog, want it inside the confirmation")
			}
		})
	}
}

func TestPerfumeDetailOpensPhotoManagementWithoutPhotos(t *testing.T) {
	cases := []struct {
		name     string
		photos   []perfume.Photo
		wantOpen bool
	}{
		{name: "no photos", wantOpen: true},
		{name: "has a photo", photos: []perfume.Photo{{ID: 3}}, wantOpen: false},
	}

	openDetails := regexp.MustCompile(`<details[^>]*\sopen[\s>]`)
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			html := render(t, PerfumeDetail(PerfumeDetailData{Perfume: perfume.Perfume{ID: 7, Photos: testCase.photos}}))
			if got := openDetails.MatchString(html); got != testCase.wantOpen {
				t.Errorf("got open %v, want %v", got, testCase.wantOpen)
			}
		})
	}
}

func TestPerfumeDetailNamesEachPhotoDeleteButton(t *testing.T) {
	html := render(t, PerfumeDetail(PerfumeDetailData{Perfume: perfume.Perfume{ID: 7, Photos: []perfume.Photo{{ID: 3}, {ID: 4}}}}))

	for _, label := range []string{"Foto 1 löschen", "Foto 2 löschen"} {
		t.Run(label, func(t *testing.T) {
			if !strings.Contains(html, `aria-label="`+label+`"`) {
				t.Errorf("got no button with this name, want aria-label %q", label)
			}
		})
	}
}

func TestPerfumeDetailNamesTheMainDirectionFirst(t *testing.T) {
	item := withDirections(perfume.Perfume{MainDirection: perfume.DirectionSweetGourmand}, perfume.DirectionAmber, perfume.DirectionSweetGourmand)

	_, badges, _ := strings.Cut(render(t, PerfumeDetail(PerfumeDetailData{Perfume: item})), `aria-label="Duftrichtungen"`)

	if main, other := strings.Index(badges, "süß, Gourmand"), strings.Index(badges, "Amber, orientalisch"); main < 0 || main > other {
		t.Errorf("got the main direction at %d and the other at %d, want the main one first", main, other)
	}
}

func TestPerfumeDetailGalleryColorBarAndThumbnails(t *testing.T) {
	t.Run("one photo has color bar after gallery image and no thumbnail links", func(t *testing.T) {
		item := withDirections(perfume.Perfume{
			ID:     7,
			Name:   "Terre",
			Photos: []perfume.Photo{{ID: 3}},
		}, perfume.DirectionWoody, perfume.DirectionSpicy)

		html := render(t, PerfumeDetail(PerfumeDetailData{Perfume: item}))
		gallery, _, _ := strings.Cut(html, "<header")

		lastImg := strings.LastIndex(gallery, "<img")
		barPos := strings.Index(gallery, "bg-direction-woody")
		if lastImg < 0 || barPos <= lastImg {
			t.Errorf("got last gallery img at %d and color bar at %d, want bar after gallery img", lastImg, barPos)
		}
		if strings.Contains(gallery, `href="#photo-`) {
			t.Errorf("got thumbnail links for single photo in %q, want none", gallery)
		}
	})

	t.Run("two photos render anchor thumbnails and color bar after gallery slides", func(t *testing.T) {
		item := withDirections(perfume.Perfume{
			ID:     7,
			Name:   "Terre",
			Photos: []perfume.Photo{{ID: 3}, {ID: 4}},
		}, perfume.DirectionWoody, perfume.DirectionSpicy)

		html := render(t, PerfumeDetail(PerfumeDetailData{Perfume: item}))
		gallery, _, _ := strings.Cut(html, "<header")

		slideTwo := strings.Index(gallery, `id="photo-4"`)
		barPos := strings.LastIndex(gallery, "bg-direction-woody")
		if slideTwo < 0 || barPos <= slideTwo {
			t.Errorf("got second slide at %d and color bar at %d, want bar after gallery slides", slideTwo, barPos)
		}
		for _, want := range []string{`href="#photo-3"`, `aria-label="Foto 1 zeigen"`, `href="#photo-4"`, `aria-label="Foto 2 zeigen"`} {
			if !strings.Contains(gallery, want) {
				t.Errorf("got %q, want %q in gallery", gallery, want)
			}
		}
	})
}

func TestPerfumeDetailPencilAndInfoIconButtons(t *testing.T) {
	html := render(t, PerfumeDetail(PerfumeDetailData{Perfume: perfume.Perfume{
		ID:    7,
		Name:  "Terre",
		Notes: []perfume.Note{{Layer: perfume.LayerTop, Name: "Bergamotte"}},
	}}))

	if strings.Contains(html, "Werte verstellen") {
		t.Errorf("got text link Werte verstellen in %q, want pencil icon button", html)
	}

	_, scalesPart, foundScales := strings.Cut(html, `id="scales"`)
	if !foundScales {
		t.Fatalf("got no id=\"scales\" in %q", html)
	}
	summaryPart, _, _ := strings.Cut(scalesPart, "</summary>")
	if !strings.Contains(summaryPart, `aria-label="Sillage und Haltbarkeit ändern"`) || !strings.Contains(summaryPart, "<svg") {
		t.Errorf("got summary %q, want aria-label and svg icon", summaryPart)
	}

	creditsPattern := regexp.MustCompile(`<a[^>]*href="/credits"[^>]*aria-label="Bildnachweis"[^>]*>(?s:.*?)<svg(?s:.*?)</a>`)
	if !creditsPattern.MatchString(html) {
		t.Errorf("got %q, want /credits link with aria-label Bildnachweis and svg icon", html)
	}
}
