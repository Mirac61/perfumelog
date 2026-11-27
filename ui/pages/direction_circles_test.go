package pages

import (
	"perfumelog/internal/perfume"
	"strings"
	"testing"
)

func TestDirectionCircles(t *testing.T) {
	t.Run("nothing without directions", func(t *testing.T) {
		if html := render(t, directionCircles(nil, true)); html != "" {
			t.Errorf("got %q, want empty output", html)
		}
	})

	t.Run("renders three sizes, screen reader words, and estimate hint when estimated", func(t *testing.T) {
		sizes := []perfume.DirectionSize{
			{Direction: perfume.DirectionCitrusFresh, Size: 3},
			{Direction: perfume.DirectionFloral, Size: 2},
			{Direction: perfume.DirectionWoody, Size: 1},
		}

		html := render(t, directionCircles(sizes, true))

		for _, part := range []string{
			`aria-label="Duftrichtungen"`,
			"size-7", "bg-direction-citrus-fresh", "zitrisch, frisch", "viel",
			"size-5", "bg-direction-floral", "blumig", "mittel",
			"size-3.5", "bg-direction-woody", "holzig", "wenig",
			"Größe aus den Noten geschätzt",
		} {
			if !strings.Contains(html, part) {
				t.Errorf("got %q, want %q in it", html, part)
			}
		}
	})

	t.Run("omits estimate hint without known direction notes", func(t *testing.T) {
		sizes := []perfume.DirectionSize{{Direction: perfume.DirectionWoody, Size: 3}}

		html := render(t, directionCircles(sizes, false))

		if strings.Contains(html, "Größe aus den Noten geschätzt") {
			t.Errorf("got estimate hint in %q, want none", html)
		}
	})
}
