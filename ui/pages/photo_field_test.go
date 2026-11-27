package pages

import (
	"perfumelog/internal/perfume"
	"strings"
	"testing"
)

func withDirections(item perfume.Perfume, directions ...perfume.Direction) perfume.Perfume {
	for _, direction := range directions {
		item.Tags = append(item.Tags, perfume.Tag{Kind: perfume.TagKindDirection, Value: string(direction)})
	}
	return item
}

func TestPhotoField(t *testing.T) {
	photos := []perfume.Photo{{ID: 3}, {ID: 4}}

	cases := []struct {
		name     string
		item     perfume.Perfume
		size     photoSize
		priority photoPriority
		fit      photoFit
		want     []string
		unwanted []string
	}{
		{
			name:     "calm without direction",
			item:     perfume.Perfume{Name: "Le Male"},
			want:     []string{"bg-muted", ">LM<"},
			unwanted: []string{"bg-direction-", "<img"},
		},
		{
			name:     "initials without photo stay calm with woody direction",
			item:     withDirections(perfume.Perfume{Name: "Le Male", MainDirection: perfume.DirectionWoody}, perfume.DirectionCitrusFresh, perfume.DirectionWoody),
			want:     []string{"bg-muted", ">LM<"},
			unwanted: []string{"bg-direction-", "<img"},
		},
		{
			name:     "first photo as thumbnail without direction color",
			item:     withDirections(perfume.Perfume{Photos: photos}, perfume.DirectionWoody),
			size:     thumbPhoto,
			want:     []string{"bg-muted", `src="/photos/3?size=thumb"`, `loading="lazy"`},
			unwanted: []string{"bg-direction-", "/photos/4", "inset-", "fetchpriority"},
		},
		{
			name:     "first photo in full as hero without lazy loading",
			item:     withDirections(perfume.Perfume{Photos: photos}, perfume.DirectionWoody),
			size:     fullPhoto,
			priority: heroPhoto,
			want:     []string{"bg-muted", `src="/photos/3"`, `fetchpriority="high"`},
			unwanted: []string{"bg-direction-", "size=thumb", "inset-", `loading="lazy"`},
		},
		{
			name:     "carousel photo has low priority and lazy loading",
			item:     perfume.Perfume{Photos: photos},
			size:     fullPhoto,
			priority: carouselPhoto,
			want:     []string{`src="/photos/3"`, `fetchpriority="low"`, `loading="lazy"`},
		},
		{
			name:     "source photo gets a white surface",
			item:     perfume.Perfume{Photos: []perfume.Photo{{ID: 3, Origin: perfume.PhotoOriginSource}}},
			fit:      coverWhenMatchingPhoto,
			want:     []string{"bg-white", "object-contain", `src="/photos/3"`},
			unwanted: []string{"bg-muted", "data-photo-fit"},
		},
		{
			name:     "own photo may fill a matching frame",
			item:     perfume.Perfume{Photos: []perfume.Photo{{ID: 3, Origin: perfume.PhotoOriginOwn}}},
			fit:      coverWhenMatchingPhoto,
			want:     []string{"bg-muted", "object-contain", `data-photo-fit="cover"`},
			unwanted: []string{"bg-white"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			html := render(t, photoField(testCase.item, testCase.size, testCase.priority, testCase.fit, ""))

			for _, part := range testCase.want {
				if !strings.Contains(html, part) {
					t.Errorf("got %q, want %q in it", html, part)
				}
			}
			for _, part := range testCase.unwanted {
				if strings.Contains(html, part) {
					t.Errorf("got %q, want no %q in it", html, part)
				}
			}
		})
	}
}

func TestInitials(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{name: "Le Male", want: "LM"},
		{name: "Bleu de Chanel", want: "BC"},
		{name: "Acqua di Giò Profondo Lights", want: "AG"},
		{name: "1 Million", want: "1M"},
		{name: "sauvage elixir", want: "SE"},
		{name: "Éclat", want: "É"},
		{name: "  ", want: ""},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := initials(testCase.name); got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestColorBar(t *testing.T) {
	t.Run("nothing without direction", func(t *testing.T) {
		if html := render(t, colorBar(nil)); html != "" {
			t.Errorf("got %q, want nothing", html)
		}
	})

	t.Run("sections without names", func(t *testing.T) {
		html := render(t, colorBar([]perfume.Direction{perfume.DirectionWoody, perfume.DirectionAmber}))

		for _, part := range []string{"bg-direction-woody", "bg-direction-amber"} {
			if !strings.Contains(html, part) {
				t.Errorf("got %q, want %q in it", html, part)
			}
		}
		if strings.Contains(html, "holzig") {
			t.Errorf("got %q, want no direction label in colorBar", html)
		}
	})
}

func TestColorBand(t *testing.T) {
	t.Run("nothing without direction", func(t *testing.T) {
		if html := render(t, colorBand(nil)); html != "" {
			t.Errorf("got %q, want nothing", html)
		}
	})

	t.Run("bar and names", func(t *testing.T) {
		html := render(t, colorBand([]perfume.Direction{perfume.DirectionWoody, perfume.DirectionAmber}))

		for _, part := range []string{"bg-direction-woody", "bg-direction-amber", "holzig", "Amber, orientalisch"} {
			if !strings.Contains(html, part) {
				t.Errorf("got %q, want %q in it", html, part)
			}
		}
	})
}
