package pages

import (
	"context"
	"io/fs"
	"os"
	"perfumelog/internal/perfume"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func render(t *testing.T, component templ.Component) string {
	t.Helper()

	var html strings.Builder
	if err := component.Render(context.Background(), &html); err != nil {
		t.Fatalf("render: %v", err)
	}
	return html.String()
}

// Tailwind builds only classes it can read as a whole word in a source file.
func tailwindSources(t *testing.T) string {
	t.Helper()

	pages := os.DirFS(".")
	entries, err := fs.ReadDir(pages, ".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}

	var sources strings.Builder
	for _, entry := range entries {
		name := entry.Name()
		isGenerated := strings.HasSuffix(name, "_templ.go")
		isTest := strings.HasSuffix(name, "_test.go")
		if isGenerated || isTest {
			continue
		}
		content, err := fs.ReadFile(pages, name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		sources.Write(content)
	}
	return sources.String()
}

func TestDirectionColorsReachTheStylesheet(t *testing.T) {
	theme, err := os.ReadFile("../assets/css/app.css")
	if err != nil {
		t.Fatalf("read theme: %v", err)
	}
	sources := tailwindSources(t)
	colorClass := regexp.MustCompile(`bg-direction-[a-z_-]+`)

	for _, direction := range perfume.Directions() {
		t.Run(string(direction), func(t *testing.T) {
			tags := []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(direction)}}
			class := colorClass.FindString(render(t, PerfumeDetail(PerfumeDetailData{Perfume: perfume.Perfume{Tags: tags}})))

			variable := "--color-" + strings.TrimPrefix(class, "bg-") + ":"
			if !strings.Contains(string(theme), variable) {
				t.Errorf("got class %q without theme variable, want %q in app.css", class, variable)
			}
			if !strings.Contains(sources, `"`+class+`"`) {
				t.Errorf("got class %q only assembled at runtime, want it written out in a source file", class)
			}
		})
	}
}

func TestPerfumeFormChoicesAreNativeCheckboxes(t *testing.T) {
	html := render(t, PerfumeForm(PerfumeFormData{
		Seasons: []perfume.Season{perfume.SeasonAutumn},
	}))

	if strings.Contains(html, `role="checkbox"`) {
		t.Errorf("got a visible checkbox component, want only the native input inside the chip")
	}

	cases := []struct {
		name    string
		value   string
		checked bool
	}{
		{name: "seasons", value: "autumn", checked: true},
		{name: "seasons", value: "winter", checked: false},
		{name: "directions", value: "woody", checked: false},
		{name: "daytimes", value: "day", checked: false},
		{name: "occasions", value: "work", checked: false},
	}

	for _, testCase := range cases {
		t.Run(testCase.name+" "+testCase.value, func(t *testing.T) {
			pattern := `<input type="checkbox" class="sr-only" name="` + testCase.name + `" value="` + testCase.value + `"( checked)?>`
			match := regexp.MustCompile(pattern).FindStringSubmatch(html)
			if match == nil {
				t.Fatalf("got no hidden native checkbox, want one matching %s", pattern)
			}
			if checked := match[1] != ""; checked != testCase.checked {
				t.Errorf("got checked %v, want %v", checked, testCase.checked)
			}
		})
	}
}

func TestComboFormChoicesAreNativeCheckboxes(t *testing.T) {
	html := render(t, ComboForm(ComboFormData{
		Seasons:   []perfume.Season{perfume.SeasonSummer},
		Occasions: []perfume.Occasion{perfume.OccasionDate},
	}))

	if strings.Contains(html, `role="checkbox"`) {
		t.Errorf("got a visible checkbox component, want only the native input inside the chip")
	}

	if !strings.Contains(html, `name="seasons" value="summer" checked`) {
		t.Errorf("want summer checked")
	}
	if !strings.Contains(html, `name="occasions" value="date" checked`) {
		t.Errorf("want date checked")
	}
}
