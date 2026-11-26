package pages

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// tracks lists per row the segments as "width" or "width*" for the marked one.
func tracks(html string) [][]string {
	var result [][]string
	for _, track := range regexp.MustCompile(`data-track[^>]*>((?:<span[^>]*></span>)*)</div>`).FindAllStringSubmatch(html, -1) {
		var segments []string
		for _, segment := range regexp.MustCompile(`<span class="([^"]*)" style="flex-grow:\s*(\d+);?"`).FindAllStringSubmatch(track[1], -1) {
			width := segment[2]
			if strings.Contains(segment[1], "bg-foreground") {
				width += "*"
			}
			segments = append(segments, width)
		}
		result = append(result, segments)
	}
	return result
}

func TestTimelines(t *testing.T) {
	long, short := 4, 1

	cases := []struct {
		name   string
		html   string
		tracks [][]string
		want   []string
	}{
		{
			name:   "longevity marks the span of the level",
			html:   render(t, longevityTimeline(&long, &short)),
			tracks: [][]string{{"2", "2", "4", "4*", "2"}, {"2*", "2", "4", "4", "2"}},
			want:   []string{"angegeben", "lang, 8 bis 12 Stunden", "bei mir", "sehr kurz, unter 2 Stunden", ">ab 12</span>"},
		},
		{
			name:   "open longevity is an empty row",
			html:   render(t, longevityTimeline(nil, nil)),
			tracks: [][]string{{"2", "2", "4", "4", "2"}, {"2", "2", "4", "4", "2"}},
			want:   []string{"noch offen"},
		},
		{
			name:   "sillage has five equal steps",
			html:   render(t, sillageTimeline(&long, nil)),
			tracks: [][]string{{"1", "1", "1", "1*", "1"}, {"1", "1", "1", "1", "1"}},
			want:   []string{"stark", "noch offen", ">hautnah</span>", ">raumfüllend</span>"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := tracks(testCase.html)
			if !slices.EqualFunc(got, testCase.tracks, slices.Equal[[]string]) {
				t.Errorf("got tracks %v, want %v", got, testCase.tracks)
			}
			for _, part := range testCase.want {
				if !strings.Contains(testCase.html, part) {
					t.Errorf("got %q, want %q in it", testCase.html, part)
				}
			}
		})
	}
}
