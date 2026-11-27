package pages

import (
	"perfumelog/internal/perfume"
	"regexp"
	"strings"
	"testing"
)

func TestSuitabilityEmpty(t *testing.T) {
	tags := []perfume.Tag{{Kind: perfume.TagKindDirection, Value: string(perfume.DirectionWoody)}}
	if html := render(t, suitability(tags)); html != "" {
		t.Errorf("got %q, want empty output", html)
	}
}

func TestSuitabilitySeasonAndDaytimeRows(t *testing.T) {
	tags := []perfume.Tag{
		{Kind: perfume.TagKindSeason, Value: string(perfume.SeasonAutumn)},
		{Kind: perfume.TagKindDaytime, Value: string(perfume.DaytimeEvening)},
	}

	html := render(t, suitability(tags))

	for _, part := range []string{
		"Jahreszeit", "Frühling", "Sommer", "Herbst", "Winter",
		"Tageszeit", "Tag", "Abend",
	} {
		if !strings.Contains(html, part) {
			t.Errorf("got %q, want %q in it", html, part)
		}
	}
	if strings.Contains(html, "Anlass") {
		t.Errorf("got Anlass row in %q, want none", html)
	}
	if got := strings.Count(html, "data-active"); got != 2 {
		t.Errorf("got %d active items, want 2", got)
	}
	if got := strings.Count(html, "passt nicht"); got != 4 {
		t.Errorf("got %d inactive sr-only hints, want 4", got)
	}
	for _, activeWord := range []string{"Herbst", "Abend"} {
		pattern := `<li[^>]*data-active[^>]*>(?s:[^<]*|<[^/]|</[^l])*` + activeWord
		if !regexp.MustCompile(pattern).MatchString(html) {
			t.Errorf("got %q without data-active on %s", html, activeWord)
		}
	}
}

func TestSuitabilitySingleOccasionRow(t *testing.T) {
	tags := []perfume.Tag{{Kind: perfume.TagKindOccasion, Value: string(perfume.OccasionDate)}}

	html := render(t, suitability(tags))

	for _, part := range []string{"Anlass", "Date", "data-active"} {
		if !strings.Contains(html, part) {
			t.Errorf("got %q, want %q in it", html, part)
		}
	}
	for _, unwanted := range []string{"Jahreszeit", "Tageszeit", "Sport", "Alltag", "passt nicht"} {
		if strings.Contains(html, unwanted) {
			t.Errorf("got %q in %q, want it left out", unwanted, html)
		}
	}
}
