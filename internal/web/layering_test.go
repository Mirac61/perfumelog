package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func createTwoTestPerfumes(t *testing.T, server *Server, cookie *http.Cookie) (string, string) {
	t.Helper()
	firstPath := createPerfume(t, server, cookie, url.Values{
		"name":           {"Aventus"},
		"brand":          {"Creed"},
		"directions":     {"citrus_fresh"},
		"main_direction": {"citrus_fresh"},
		"notes_base":     {"Zeder"},
	})
	secondPath := createPerfume(t, server, cookie, url.Values{
		"name":           {"Hacivat"},
		"brand":          {"Nishane"},
		"directions":     {"citrus_fresh"},
		"main_direction": {"citrus_fresh"},
		"notes_base":     {"Cedar"},
	})
	firstID := strings.TrimPrefix(firstPath, "/perfumes/")
	secondID := strings.TrimPrefix(secondPath, "/perfumes/")
	return firstID, secondID
}

func TestLayeringPageEmptyAndSelect(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)

	// Less than 2 perfumes: shows notice
	emptyRes := getAs(t, server, "/layering", cookie)
	if emptyRes.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", emptyRes.Code)
	}
	if !strings.Contains(emptyRes.Body.String(), "Zu wenige Parfüms") {
		t.Errorf("expected 'Zu wenige Parfüms' in empty layering page")
	}

	firstID, secondID := createTwoTestPerfumes(t, server, cookie)

	// Select 1st perfume on /layering: partner suggestions appear
	singleRes := getAs(t, server, "/layering?first="+firstID, cookie)
	if singleRes.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", singleRes.Code)
	}
	singleBody := singleRes.Body.String()
	if !strings.Contains(singleBody, "Könnte zu Aventus passen") || !strings.Contains(singleBody, "Hacivat") {
		t.Errorf("got %q, want partner suggestion for Hacivat", singleBody)
	}

	// Select both perfumes: pair analysis appears
	pairRes := getAs(t, server, "/layering?first="+firstID+"&second="+secondID, cookie)
	if pairRes.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", pairRes.Code)
	}
	pairBody := pairRes.Body.String()
	if !strings.Contains(pairBody, "Aventus & Hacivat") || !strings.Contains(pairBody, "Was dafür spricht") {
		t.Errorf("got %q, want pair analysis for Aventus & Hacivat", pairBody)
	}
}

func TestLayeringCreateDuplicateAndValidation(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	firstID, secondID := createTwoTestPerfumes(t, server, cookie)

	comboForm := url.Values{
		"first_perfume_id":  {firstID},
		"second_perfume_id": {secondID},
		"rating":            {"5"},
		"note":              {"Klasse Sommerkombi"},
		"occasions":         {"daily", "date"},
		"seasons":           {"summer"},
	}

	createRes := postAs(t, server, "/layering", comboForm, cookie)
	if createRes.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want 303 redirect", createRes.Code)
	}

	// Verify combo appears in list
	listRes := getAs(t, server, "/layering", cookie)
	listBody := listRes.Body.String()
	if !strings.Contains(listBody, "Klasse Sommerkombi") || !strings.Contains(listBody, "(1)") {
		t.Errorf("got %q, want saved combo in list", listBody)
	}

	// Detail page of first perfume shows tested combo and combo count
	detailRes := getAs(t, server, "/perfumes/"+firstID, cookie)
	detailBody := detailRes.Body.String()
	if !strings.Contains(detailBody, "Getestet") || !strings.Contains(detailBody, "Klasse Sommerkombi") {
		t.Errorf("got %q, want tested combo on detail page", detailBody)
	}
	if !strings.Contains(detailBody, "und einer Kombi gelöscht") {
		t.Errorf("got %q, want deletion description with combo count", detailBody)
	}

	// Direct duplicate rejected and points at the saved combo
	dupRes := postAs(t, server, "/layering", comboForm, cookie)
	if dupRes.Code != http.StatusUnprocessableEntity {
		t.Errorf("got status %d, want 422 for duplicate combo", dupRes.Code)
	}
	if body := dupRes.Body.String(); !strings.Contains(body, "Zur gespeicherten Kombi") || !strings.Contains(body, `href="/layering/1/edit"`) {
		t.Errorf("got %q, want a link to the saved combo", body)
	}

	// Reverse duplicate rejected
	revRes := postAs(t, server, "/layering", url.Values{
		"first_perfume_id":  {secondID},
		"second_perfume_id": {firstID},
		"rating":            {"4"},
	}, cookie)
	if revRes.Code != http.StatusUnprocessableEntity {
		t.Errorf("got status %d, want 422 for reverse duplicate combo", revRes.Code)
	}
	if body := revRes.Body.String(); !strings.Contains(body, `href="/layering/1/edit"`) {
		t.Errorf("got %q, want a link to the saved combo for reversed order", body)
	}

	// Same perfume rejected
	sameRes := postAs(t, server, "/layering", url.Values{
		"first_perfume_id":  {firstID},
		"second_perfume_id": {firstID},
	}, cookie)
	if sameRes.Code != http.StatusUnprocessableEntity {
		t.Errorf("got status %d, want 422 for same perfume twice", sameRes.Code)
	}
}

func TestLayeringEditDeleteAndAccountIsolation(t *testing.T) {
	server := newTestServer(t)
	cookie := signUp(t, server)
	firstID, secondID := createTwoTestPerfumes(t, server, cookie)

	postAs(t, server, "/layering", url.Values{
		"first_perfume_id":  {firstID},
		"second_perfume_id": {secondID},
		"rating":            {"5"},
		"note":              {"Originale Notiz"},
	}, cookie)

	// User 2 cannot access user 1's combo
	cookieTwo := addSecondAccount(t, server)
	listTwo := getAs(t, server, "/layering", cookieTwo)
	if strings.Contains(listTwo.Body.String(), "Originale Notiz") {
		t.Errorf("user 2 should not see user 1's combos")
	}

	editRes := getAs(t, server, "/layering/1/edit", cookieTwo)
	if editRes.Code != http.StatusNotFound {
		t.Errorf("got status %d, want 404 for foreign combo edit", editRes.Code)
	}

	// User 1 edits combo
	updateRes := postAs(t, server, "/layering/1", url.Values{
		"first_perfume_id":  {firstID},
		"second_perfume_id": {secondID},
		"rating":            {"4"},
		"note":              {"Aktualisierte Notiz"},
	}, cookie)
	if updateRes.Code != http.StatusSeeOther {
		t.Fatalf("got status %d on update, want 303", updateRes.Code)
	}

	// User 1 deletes combo
	delRes := postAs(t, server, "/layering/1/delete", url.Values{}, cookie)
	if delRes.Code != http.StatusSeeOther {
		t.Fatalf("got status %d on delete, want 303", delRes.Code)
	}

	listAfterDel := getAs(t, server, "/layering", cookie)
	if strings.Contains(listAfterDel.Body.String(), "Aktualisierte Notiz") {
		t.Errorf("combo still present after deletion")
	}
}
