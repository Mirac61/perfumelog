package web

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type logCase struct {
	name        string
	method      string
	target      string
	status      int
	writeBody   bool
	wantLog     []string
	wantMissing []string
}

func TestLogRequests(t *testing.T) {
	cases := []logCase{
		{
			name:        "method path status and duration",
			method:      http.MethodGet,
			target:      "/collection?season=summer",
			status:      http.StatusOK,
			wantLog:     []string{"method=GET", "path=/collection", "status=200", "duration="},
			wantMissing: []string{"season=summer"},
		},
		{
			name:    "not found keeps its status",
			method:  http.MethodGet,
			target:  "/missing",
			status:  http.StatusNotFound,
			wantLog: []string{"method=GET", "path=/missing", "status=404"},
		},
		{
			name:      "written body counts as ok",
			method:    http.MethodPost,
			target:    "/layering",
			writeBody: true,
			wantLog:   []string{"method=POST", "path=/layering", "status=200"},
		},
		{
			name:        "assets stay quiet",
			method:      http.MethodGet,
			target:      "/assets/css/output.css",
			status:      http.StatusOK,
			wantMissing: []string{"method=", "path="},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			line := loggedLine(t, testCase)
			assertLogContains(t, line, testCase.wantLog)
			assertLogMissing(t, line, testCase.wantMissing)
		})
	}
}

func loggedLine(t *testing.T, testCase logCase) string {
	t.Helper()

	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, nil))
	handler := logRequests(logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if testCase.writeBody {
			_, _ = w.Write([]byte("ok"))
			return
		}
		w.WriteHeader(testCase.status)
	}))

	request := httptest.NewRequestWithContext(t.Context(), testCase.method, testCase.target, nil)
	handler.ServeHTTP(httptest.NewRecorder(), request)
	return output.String()
}

func assertLogContains(t *testing.T, line string, wants []string) {
	t.Helper()

	for _, want := range wants {
		if !strings.Contains(line, want) {
			t.Errorf("got %q, want it to contain %q", line, want)
		}
	}
}

func assertLogMissing(t *testing.T, line string, missing []string) {
	t.Helper()

	for _, value := range missing {
		if strings.Contains(line, value) {
			t.Errorf("got %q, want it to miss %q", line, value)
		}
	}
}
