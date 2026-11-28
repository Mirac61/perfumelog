package layouts

import (
	"strings"
	"testing"
)

func TestNavigationContainsPurchaseCheck(t *testing.T) {
	var output strings.Builder
	if err := navigation(SectionPurchase).Render(t.Context(), &output); err != nil {
		t.Fatalf("render navigation: %v", err)
	}

	html := output.String()
	for _, want := range []string{"Was trage ich?", "Inventur", "Layering", "Kaufcheck", "Neues Parfüm"} {
		if !strings.Contains(html, want) {
			t.Errorf("got navigation without %q", want)
		}
	}
	if !strings.Contains(html, `href="/purchase"`) {
		t.Error("got navigation without purchase link")
	}
	if !strings.Contains(html, `aria-current="page"`) {
		t.Error("got navigation without current page")
	}
	if !strings.Contains(html, "grid-cols-5") {
		t.Error("got mobile navigation without five columns")
	}
}
