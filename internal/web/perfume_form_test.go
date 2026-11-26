package web

import "testing"

func TestParseLevel(t *testing.T) {
	cases := []struct {
		value string
		want  int
		valid bool
	}{
		{value: "", valid: true},
		{value: "0", valid: true},
		{value: "1", want: 1, valid: true},
		{value: "5", want: 5, valid: true},
		{value: "6"},
		{value: "-1"},
		{value: "x"},
	}

	for _, testCase := range cases {
		t.Run(testCase.value, func(t *testing.T) {
			level, valid := parseLevel(testCase.value)
			if valid != testCase.valid {
				t.Fatalf("got valid %v, want %v", valid, testCase.valid)
			}
			got := 0
			if level != nil {
				got = *level
			}
			isOpen := level == nil
			if got != testCase.want || (testCase.want == 0 && !isOpen) {
				t.Errorf("got level %d (open %v), want %d", got, isOpen, testCase.want)
			}
		})
	}
}
