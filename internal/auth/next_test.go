package auth

import "testing"

func TestSafeNextStaysOnThisServer(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  string
	}{
		{name: "own path", value: "/perfumes/7?saved=1", want: "/perfumes/7?saved=1"},
		{name: "empty", value: "", want: "/"},
		{name: "other host", value: "https://evil.example", want: "/"},
		{name: "protocol relative", value: "//evil.example", want: "/"},
		{name: "backslash", value: `/\evil.example`, want: "/"},
		// Browsers drop tabs and line breaks, which turns these into "//evil.example".
		{name: "tab between slashes", value: "/\t/evil.example", want: "/"},
		{name: "line break between slashes", value: "/\n/evil.example", want: "/"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := SafeNext(testCase.value); got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}
