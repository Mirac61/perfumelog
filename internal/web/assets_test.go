package web

import (
	"net/http"
	"testing"
)

func TestAssetsAreServedWithoutSourceFiles(t *testing.T) {
	server := newTestServer(t)
	nobody := &http.Cookie{Name: "stranger", Value: "x"} //nolint:gosec // Testwert, den der Server nie setzt

	cases := []struct {
		path   string
		status int
	}{
		{path: "/assets/notes/rose.jpg", status: http.StatusOK},
		{path: "/assets/icons/icon.svg", status: http.StatusOK},
		{path: "/assets/icons/apple-touch-icon.png", status: http.StatusOK},
		{path: "/assets/js/level-slider.js", status: http.StatusOK},
		{path: "/assets/js/loading.js", status: http.StatusOK},
		{path: "/assets/css/app.css", status: http.StatusOK},
		{path: "/assets/assets.go", status: http.StatusNotFound},
		{path: "/assets/note_credits.go", status: http.StatusNotFound},
		{path: "/assets/note_credits_test.go", status: http.StatusNotFound},
	}

	for _, testCase := range cases {
		t.Run(testCase.path, func(t *testing.T) {
			if got := getAs(t, server, testCase.path, nobody).Code; got != testCase.status {
				t.Errorf("got status %d, want %d", got, testCase.status)
			}
		})
	}
}
