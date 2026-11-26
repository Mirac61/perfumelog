package web

import (
	"net/http"
	"net/url"
	"testing"
)

func TestErrorsExplainThemselvesAndOfferAWayBack(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	handler := server.routes()
	for range 10 {
		request := formRequest(t, "/perfumes/lookup", url.Values{"q": {"du"}}, cookie)
		record(handler, request)
	}

	cases := []struct {
		name    string
		request *http.Request
		status  int
		message string
	}{
		{name: "unknown perfume", request: getRequest(t, "/perfumes/999", cookie), status: http.StatusNotFound, message: "Das gibt es nicht"},
		{name: "unknown address", request: getRequest(t, "/nirgendwo", cookie), status: http.StatusNotFound, message: "Das gibt es nicht"},
		{name: "too many searches", request: formRequest(t, "/perfumes/lookup", url.Values{"q": {"du"}}, cookie), status: http.StatusTooManyRequests, message: "Zu viele Anfragen"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := record(handler, testCase.request)

			if response.Code != testCase.status {
				t.Fatalf("got status %d, want %d", response.Code, testCase.status)
			}
			assertPage(t, response.Body.String(), []string{testCase.message, `<a href="/"`, `lang="de"`}, nil)
		})
	}
}
