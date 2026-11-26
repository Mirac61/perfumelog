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

func TestColorField(t *testing.T) {
	photos := []perfume.Photo{{ID: 3}, {ID: 4}}

	cases := []struct {
		name     string
		item     perfume.Perfume
		size     photoSize
		want     []string
		unwanted []string
	}{
		{
			name:     "calm without direction",
			item:     perfume.Perfume{Name: "Le Male"},
			want:     []string{"bg-muted"},
			unwanted: []string{"bg-direction-"},
		},
		{
			name:     "initials without photo",
			item:     withDirections(perfume.Perfume{Name: "Le Male"}, perfume.DirectionWoody),
			want:     []string{"bg-direction-woody", ">LM<", "bg-card"},
			unwanted: []string{"<img"},
		},
		{
			name:     "main direction colors the field",
			item:     withDirections(perfume.Perfume{MainDirection: perfume.DirectionWoody}, perfume.DirectionCitrusFresh, perfume.DirectionWoody),
			want:     []string{"bg-direction-woody"},
			unwanted: []string{"bg-direction-citrus-fresh"},
		},
		{
			name:     "first photo as thumbnail",
			item:     perfume.Perfume{Photos: photos},
			size:     thumbPhoto,
			want:     []string{`src="/photos/3?size=thumb"`},
			unwanted: []string{"/photos/4"},
		},
		{
			name:     "first photo in full",
			item:     perfume.Perfume{Photos: photos},
			size:     fullPhoto,
			want:     []string{`src="/photos/3"`},
			unwanted: []string{"size=thumb"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			html := render(t, colorField(testCase.item, testCase.size, ""))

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

func TestColorBand(t *testing.T) {
	t.Run("nothing without direction", func(t *testing.T) {
		if html := render(t, colorBand(nil)); html != "" {
			t.Errorf("got %q, want nothing", html)
		}
	})

	t.Run("one section and name per direction", func(t *testing.T) {
		html := render(t, colorBand([]perfume.Direction{perfume.DirectionWoody, perfume.DirectionAmber}))

		for _, part := range []string{"bg-direction-woody", "bg-direction-amber", "holzig", "Amber, orientalisch"} {
			if !strings.Contains(html, part) {
				t.Errorf("got %q, want %q in it", html, part)
			}
		}
	})
}
