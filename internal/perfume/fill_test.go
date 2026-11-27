package perfume_test

import (
	"errors"
	"perfumelog/internal/perfume"
	"testing"
)

func intPtr(value int) *int { return &value }

func TestFillLevelFor(t *testing.T) {
	cases := []struct {
		name      string
		remaining int
		size      int
		want      perfume.FillLevel
	}{
		{name: "0 of 100 is empty", remaining: 0, size: 100, want: perfume.FillLevelEmpty},
		{name: "1 of 100 is low", remaining: 1, size: 100, want: perfume.FillLevelLow},
		{name: "20 of 100 is low", remaining: 20, size: 100, want: perfume.FillLevelLow},
		{name: "21 of 100 is half", remaining: 21, size: 100, want: perfume.FillLevelHalf},
		{name: "75 of 100 is half", remaining: 75, size: 100, want: perfume.FillLevelHalf},
		{name: "76 of 100 is full", remaining: 76, size: 100, want: perfume.FillLevelFull},
		{name: "100 of 100 is full", remaining: 100, size: 100, want: perfume.FillLevelFull},
		{name: "1 of 7 is low", remaining: 1, size: 7, want: perfume.FillLevelLow},
		{name: "2 of 7 is half", remaining: 2, size: 7, want: perfume.FillLevelHalf},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := perfume.FillLevelFor(testCase.remaining, testCase.size); got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestValidateRemainingML(t *testing.T) {
	cases := []struct {
		name      string
		size      int
		remaining *int
		want      error
	}{
		{name: "remaining without size", size: 0, remaining: intPtr(10), want: perfume.ErrRemainingNeedsSize},
		{name: "negative remaining", size: 100, remaining: intPtr(-1), want: perfume.ErrRemainingInvalid},
		{name: "above bottle size", size: 100, remaining: intPtr(101), want: perfume.ErrRemainingInvalid},
		{name: "valid remaining", size: 100, remaining: intPtr(25), want: nil},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			item := perfume.Perfume{Name: "Terre", Brand: "Hermès", SizeML: testCase.size}
			item.SetRemaining(testCase.remaining)
			if err := item.Validate(); !errors.Is(err, testCase.want) {
				t.Errorf("got error %v, want %v", err, testCase.want)
			}
		})
	}
}
