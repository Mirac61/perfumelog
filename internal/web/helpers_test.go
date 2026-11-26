package web

import (
	"bytes"
	"image"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"perfumelog/internal/auth"
	"strings"
	"testing"
)

const testPassword = "ein langes passwort" //nolint:gosec // Testwert für den Testserver

func signUp(t *testing.T, server *Server) *http.Cookie {
	t.Helper()
	response := postRegister(t, server, "first@example.com", testPassword, "test-token")
	return response.Result().Cookies()[0]
}

// Registration allows only one account, so the second one goes straight into the database.
func addSecondAccount(t *testing.T, server *Server) *http.Cookie {
	t.Helper()
	hash, err := auth.NewHasher().Hash(t.Context(), testPassword)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if _, err := server.store.DB().ExecContext(t.Context(),
		`INSERT INTO users (email, password_hash, created_at) VALUES ('second@example.com', ?, '2026-01-01T00:00:00Z')`,
		hash); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	response := postLogin(t, server, "second@example.com", testPassword)
	return response.Result().Cookies()[0]
}

func send(t *testing.T, server *Server, method, path, contentType string, body io.Reader, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), method, path, body)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	server.routes().ServeHTTP(recorder, request)
	return recorder
}

func getAs(t *testing.T, server *Server, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, server, http.MethodGet, path, "", nil, cookie)
}

func postAs(t *testing.T, server *Server, path string, form url.Values, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, server, http.MethodPost, path, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()), cookie)
}

func createPerfume(t *testing.T, server *Server, cookie *http.Cookie, form url.Values) string {
	t.Helper()
	response := postAs(t, server, "/perfumes", form, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("create perfume: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	path, _, _ := strings.Cut(response.Header().Get("Location"), "?")
	return path
}

func uploadPhoto(t *testing.T, server *Server, cookie *http.Cookie, path, field string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(field, "foto.jpg")
	if err != nil {
		t.Fatalf("form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write photo: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	return send(t, server, http.MethodPost, path+"/photos", writer.FormDataContentType(), &body, cookie)
}

func assertPage(t *testing.T, page string, want, unwanted []string) {
	t.Helper()
	for _, part := range want {
		if !strings.Contains(page, part) {
			t.Errorf("got no %q", part)
		}
	}
	for _, part := range unwanted {
		if strings.Contains(page, part) {
			t.Errorf("got %q, want it left out", part)
		}
	}
}

// serve reuses one handler, so its rate limit counters add up.
func serve(t *testing.T, handler http.Handler, path string, cookie *http.Cookie) int {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Code
}

func getRequest(t *testing.T, path string, cookie *http.Cookie) *http.Request {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	request.AddCookie(cookie)
	return request
}

func formRequest(t *testing.T, path string, form url.Values, cookie *http.Cookie) *http.Request {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(cookie)
	return request
}

func record(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func testJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	var data bytes.Buffer
	if err := jpeg.Encode(&data, image.NewGray(image.Rect(0, 0, width, height)), nil); err != nil {
		t.Fatalf("jpeg: %v", err)
	}
	return data.Bytes()
}
