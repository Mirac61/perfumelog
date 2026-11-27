package web

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRejectedUploadExplainsItselfOnThePerfumePage(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	path := createPerfume(t, server, cookie, url.Values{"name": {"Testduft"}, "brand": {"Marke"}})

	pngSignature := []byte("\x89PNG\r\n\x1a\nrest")
	cases := []struct {
		name    string
		field   string
		data    []byte
		message string
	}{
		{name: "not a JPEG", field: "photo", data: pngSignature, message: "Das Bild muss ein JPEG sein"},
		{name: "too many pixels", field: "photo", data: testJPEG(t, 2400, 10), message: "maximal 2000 px"},
		{name: "too many bytes", field: "photo", data: make([]byte, maxPhotoBytes+1), message: "Das Foto ist größer als 5 MB"},
		{name: "no file", field: "other", data: pngSignature, message: "Wähl zuerst ein Foto aus"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := uploadPhoto(t, server, cookie, path, testCase.field, testCase.data)

			if response.Code != http.StatusUnprocessableEntity {
				t.Fatalf("got status %d, want %d", response.Code, http.StatusUnprocessableEntity)
			}
			page := response.Body.String()
			for _, part := range []string{testCase.message, "Testduft", `enctype="multipart/form-data"`} {
				if !strings.Contains(page, part) {
					t.Errorf("got no %q on the page", part)
				}
			}
		})
	}
}

func TestSecondAccountCannotReachForeignPerfumes(t *testing.T) {
	server := newTestServer(t)
	owner := signUp(t, server)
	path := createPerfume(t, server, owner, url.Values{"name": {"Geheimduft"}, "brand": {"Marke"}})
	if response := uploadPhoto(t, server, owner, path, "photo", testJPEG(t, 10, 10)); response.Code != http.StatusSeeOther {
		t.Fatalf("upload: got status %d, want %d", response.Code, http.StatusSeeOther)
	}
	stranger := addSecondAccount(t, server)

	cases := []struct {
		name     string
		response func(t *testing.T) int
	}{
		{name: "view", response: func(t *testing.T) int { return getAs(t, server, path, stranger).Code }},
		{name: "edit form", response: func(t *testing.T) int { return getAs(t, server, path+"/edit", stranger).Code }},
		{name: "change", response: func(t *testing.T) int {
			return postAs(t, server, path, url.Values{"name": {"x"}, "brand": {"y"}}, stranger).Code
		}},
		{name: "delete", response: func(t *testing.T) int { return postAs(t, server, path+"/delete", nil, stranger).Code }},
		{name: "upload", response: func(t *testing.T) int {
			return uploadPhoto(t, server, stranger, path, "photo", testJPEG(t, 10, 10)).Code
		}},
		{name: "view photo", response: func(t *testing.T) int { return getAs(t, server, "/photos/1", stranger).Code }},
		{name: "cover photo", response: func(t *testing.T) int { return postAs(t, server, "/photos/1/cover", nil, stranger).Code }},
		{name: "delete photo", response: func(t *testing.T) int { return postAs(t, server, "/photos/1/delete", nil, stranger).Code }},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.response(t); got != http.StatusNotFound {
				t.Errorf("got status %d, want %d", got, http.StatusNotFound)
			}
		})
	}

	ownerPhoto := getAs(t, server, "/photos/1", owner)
	if ownerPhoto.Code != http.StatusOK {
		t.Errorf("owner's photo: got status %d, want %d", ownerPhoto.Code, http.StatusOK)
	}
	if got := ownerPhoto.Header().Get("Cache-Control"); got != "private, max-age=31536000, immutable" {
		t.Errorf("got Cache-Control %q, want private immutable", got)
	}
}

func createPerfumeMultipart(t *testing.T, server *Server, cookie *http.Cookie, fields map[string]string, photo []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("write field: %v", err)
		}
	}
	if photo != nil {
		part, err := writer.CreateFormFile("photo", "flakon.jpg")
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		if _, err := part.Write(photo); err != nil {
			t.Fatalf("write photo: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	return send(t, server, http.MethodPost, "/perfumes", writer.FormDataContentType(), &body, cookie)
}

func TestCreatePerfumeWithOptionalPhoto(t *testing.T) {
	t.Run("saves photo on create", func(t *testing.T) {
		server := newTestServer(t)
		cookie := signUp(t, server)

		response := createPerfumeMultipart(t, server, cookie, map[string]string{"name": "Fotoduft", "brand": "Marke"}, testJPEG(t, 40, 40))
		if response.Code != http.StatusSeeOther {
			t.Fatalf("got status %d, want %d", response.Code, http.StatusSeeOther)
		}
		path, _, _ := strings.Cut(response.Header().Get("Location"), "?")
		detail := getAs(t, server, path, cookie).Body.String()
		assertPage(t, detail, []string{`src="/photos/1"`, "Fotoduft"}, nil)
	})

	t.Run("saves without photo when file input left empty", func(t *testing.T) {
		server := newTestServer(t)
		cookie := signUp(t, server)

		response := createPerfumeMultipart(t, server, cookie, map[string]string{"name": "Ohnefoto", "brand": "Marke"}, nil)
		if response.Code != http.StatusSeeOther {
			t.Fatalf("got status %d, want %d", response.Code, http.StatusSeeOther)
		}
	})

	t.Run("bad photo re-renders create form with entered values", func(t *testing.T) {
		server := newTestServer(t)
		cookie := signUp(t, server)

		response := createPerfumeMultipart(t, server, cookie, map[string]string{"name": "Versuch", "brand": "Haus"}, []byte("kein bild"))
		if response.Code != http.StatusUnprocessableEntity {
			t.Fatalf("got status %d, want %d", response.Code, http.StatusUnprocessableEntity)
		}
		assertPage(t, response.Body.String(), []string{"Das Bild muss ein JPEG sein", `value="Versuch"`, `value="Haus"`}, nil)
	})
}

func TestCoverPhotoSelection(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	path := createPerfume(t, server, cookie, url.Values{"name": {"Galerieduft"}, "brand": {"Marke"}})
	uploadPhoto(t, server, cookie, path, "photo", testJPEG(t, 20, 20))
	uploadPhoto(t, server, cookie, path, "photo", testJPEG(t, 30, 30))

	response := postAs(t, server, "/photos/2/cover", nil, cookie)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusSeeOther)
	}

	detail := getAs(t, server, path, cookie).Body.String()
	firstPos := strings.Index(detail, `id="photo-2"`)
	secondPos := strings.Index(detail, `id="photo-1"`)
	if firstPos < 0 || secondPos < 0 || firstPos > secondPos {
		t.Errorf("got photo-2 at %d and photo-1 at %d, want photo-2 before photo-1", firstPos, secondPos)
	}
}
