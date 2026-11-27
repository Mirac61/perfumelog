package settings_test

import (
	"perfumelog/internal/settings"
	"testing"
)

func TestThemeValid(t *testing.T) {
	tests := []struct {
		name  string
		theme settings.Theme
		want  bool
	}{
		{name: "system", theme: settings.ThemeSystem, want: true},
		{name: "light", theme: settings.ThemeLight, want: true},
		{name: "dark", theme: settings.ThemeDark, want: true},
		{name: "empty", theme: "", want: false},
		{name: "unknown", theme: "sepia", want: false},
		{name: "wrong case", theme: "Dark", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.theme.Valid(); got != test.want {
				t.Errorf("got %t, want %t", got, test.want)
			}
		})
	}
}

func TestParseTheme(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  settings.Theme
	}{
		{name: "system", value: "system", want: settings.ThemeSystem},
		{name: "light", value: "light", want: settings.ThemeLight},
		{name: "dark", value: "dark", want: settings.ThemeDark},
		{name: "empty defaults to system", value: "", want: settings.ThemeSystem},
		{name: "unknown defaults to system", value: "sepia", want: settings.ThemeSystem},
		{name: "wrong case defaults to system", value: "Dark", want: settings.ThemeSystem},
		{name: "whitespace defaults to system", value: " dark ", want: settings.ThemeSystem},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := settings.ParseTheme(test.value); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
