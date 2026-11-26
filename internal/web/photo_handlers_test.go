package web

import (
	"net/http"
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
		{name: "delete photo", response: func(t *testing.T) int { return postAs(t, server, "/photos/1/delete", nil, stranger).Code }},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.response(t); got != http.StatusNotFound {
				t.Errorf("got status %d, want %d", got, http.StatusNotFound)
			}
		})
	}

	if got := getAs(t, server, "/photos/1", owner).Code; got != http.StatusOK {
		t.Errorf("owner's photo: got status %d, want %d", got, http.StatusOK)
	}
}
