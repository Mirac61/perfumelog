package pages

import (
	"perfumelog/internal/perfume"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var twoDirections = perfume.Summary{PerDirection: []perfume.DirectionCount{
	{Direction: perfume.DirectionCitrusFresh, Count: 2},
	{Direction: perfume.DirectionWoody, Count: 1},
}}

func TestColorShelfIsLeftOutWithoutDirections(t *testing.T) {
	if html := render(t, colorShelf(perfume.Summary{Total: 3}, perfume.Filter{})); html != "" {
		t.Errorf("got %q, want nothing", html)
	}
}

func TestColorShelfIsOneBandWithShares(t *testing.T) {
	html := render(t, colorShelf(twoDirections, perfume.Filter{}))

	pieces := regexp.MustCompile(`<span class="(bg-direction-[a-z-]+)[^"]*" style="flex-grow:\s*(\d+);?"`).FindAllStringSubmatch(html, -1)

	var got []string
	for _, piece := range pieces {
		got = append(got, piece[1]+" "+piece[2])
	}
	want := []string{"bg-direction-citrus-fresh 2", "bg-direction-woody 1"}
	if !slices.Equal(got, want) {
		t.Errorf("got pieces %v, want %v", got, want)
	}
}

func TestColorShelfLegendFilters(t *testing.T) {
	html := render(t, colorShelf(twoDirections, perfume.Filter{}))

	cases := []struct {
		name  string
		href  string
		color string
		label string
		count string
	}{
		{name: "citrus", href: "/collection?direction=citrus_fresh", color: "bg-direction-citrus-fresh", label: "zitrisch, frisch", count: "2"},
		{name: "woody", href: "/collection?direction=woody", color: "bg-direction-woody", label: "holzig", count: "1"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			pattern := `<a href="` + regexp.QuoteMeta(testCase.href) + `"[^>]*>\s*<span class="[^"]*` + testCase.color +
				`[^"]*"[^>]*></span>\s*<span[^>]*>` + testCase.label + `</span>\s*<span[^>]*>` + testCase.count + `</span>`
			if !regexp.MustCompile(pattern).MatchString(html) {
				t.Errorf("got %q, want an entry matching %s", html, pattern)
			}
		})
	}
}

func TestColorShelfMarksTheActiveFilter(t *testing.T) {
	html := render(t, colorShelf(twoDirections, perfume.Filter{Direction: perfume.DirectionWoody}))

	if got := strings.Count(html, `aria-current="true"`); got != 1 {
		t.Fatalf("got %d marked sections, want 1", got)
	}
	// Tapping the marked section again removes the filter.
	if !regexp.MustCompile(`<a href="/collection" aria-current="true"`).MatchString(html) {
		t.Errorf("got %q, want the marked section to lead back to everything", html)
	}
}

func TestColorShelfFadesTheOtherPiecesWhileFiltering(t *testing.T) {
	cases := []struct {
		name   string
		filter perfume.Filter
		faded  int
	}{
		{name: "no filter"},
		{name: "woody chosen", filter: perfume.Filter{Direction: perfume.DirectionWoody}, faded: 1},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			html := render(t, colorShelf(twoDirections, testCase.filter))
			if got := strings.Count(html, "opacity-30"); got != testCase.faded {
				t.Errorf("got %d faded pieces, want %d", got, testCase.faded)
			}
		})
	}
}
