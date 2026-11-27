package pages

import (
	"strings"
	"testing"
)

func TestSpanStyle(t *testing.T) {
	cases := []struct {
		name       string
		start, end int
		total      int
		want       string
	}{
		{name: "8 to 12 of 14", start: 8, end: 12, total: 14, want: "left:57.14%;width:28.57%"},
		{name: "0 to 2 of 14", start: 0, end: 2, total: 14, want: "left:0.00%;width:14.29%"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := spanStyle(testCase.start, testCase.end, testCase.total); got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestLongevityTimeline(t *testing.T) {
	t.Run("marks both spans and hour ticks", func(t *testing.T) {
		long, short := 4, 1
		html := render(t, longevityTimeline(&long, &short))

		for _, part := range []string{
			"angegeben", "lang, 8 bis 12 Stunden",
			"bei mir", "sehr kurz, unter 2 Stunden",
			"left:57.14%;width:28.57%",
			"left:0.00%;width:14.29%",
			">0<", ">2<", ">4<", ">8<", "ab 12",
		} {
			if !strings.Contains(html, part) {
				t.Errorf("got %q, want %q in it", html, part)
			}
		}
		if got := strings.Count(html, "data-span"); got != 2 {
			t.Errorf("got %d data-span elements, want 2", got)
		}
	})

	t.Run("open longevity shows open text twice and no span", func(t *testing.T) {
		html := render(t, longevityTimeline(nil, nil))

		if got := strings.Count(html, "noch offen"); got != 2 {
			t.Errorf("got %d occurrences of noch offen, want 2", got)
		}
		if strings.Contains(html, "data-span") {
			t.Errorf("got data-span in %q, want none", html)
		}
	})
}

func TestSillageTimeline(t *testing.T) {
	strong := 4
	html := render(t, sillageTimeline(&strong, nil))

	for _, part := range []string{"stark", "noch offen", "left:75.00%", "hautnah", "raumfüllend"} {
		if !strings.Contains(html, part) {
			t.Errorf("got %q, want %q in it", html, part)
		}
	}
	if got := strings.Count(html, "data-marker"); got != 1 {
		t.Errorf("got %d data-marker elements, want 1", got)
	}
}
