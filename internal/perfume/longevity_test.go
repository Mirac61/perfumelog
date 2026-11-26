package perfume_test

import (
	"perfumelog/internal/perfume"
	"strconv"
	"testing"
)

func TestLongevityDurationAndSpan(t *testing.T) {
	cases := []struct {
		level    int
		duration string
		start    int
		end      int
		known    bool
	}{
		{level: 0},
		{level: 1, duration: "unter 2 Stunden", start: 0, end: 2, known: true},
		{level: 2, duration: "2 bis 3 Stunden", start: 2, end: 4, known: true},
		{level: 3, duration: "4 bis 7 Stunden", start: 4, end: 8, known: true},
		{level: 4, duration: "8 bis 12 Stunden", start: 8, end: 12, known: true},
		{level: 5, duration: "über 12 Stunden", start: 12, end: 14, known: true},
		{level: 6},
	}

	for _, testCase := range cases {
		t.Run(strconv.Itoa(testCase.level), func(t *testing.T) {
			if got := perfume.LongevityDuration(testCase.level); got != testCase.duration {
				t.Errorf("got duration %q, want %q", got, testCase.duration)
			}
			start, end, known := perfume.LongevitySpan(testCase.level)
			if start != testCase.start || end != testCase.end || known != testCase.known {
				t.Errorf("got span %d to %d (%v), want %d to %d (%v)", start, end, known, testCase.start, testCase.end, testCase.known)
			}
		})
	}
}

func TestLongevitySpansLeaveNoGap(t *testing.T) {
	for level := 1; level < 5; level++ {
		t.Run(strconv.Itoa(level), func(t *testing.T) {
			_, end, _ := perfume.LongevitySpan(level)
			start, _, _ := perfume.LongevitySpan(level + 1)
			if end != start {
				t.Errorf("got next start %d, want %d", start, end)
			}
		})
	}
}
