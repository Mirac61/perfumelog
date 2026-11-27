package layouts

import (
	"strings"
	"testing"
)

func TestPageSkeletonVariants(t *testing.T) {
	var page strings.Builder
	if err := PageSkeleton().Render(t.Context(), &page); err != nil {
		t.Fatalf("render page skeleton: %v", err)
	}

	kinds := []string{"home", "collection", "detail", "form", "layering", "search", "auth", "generic"}
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			if !strings.Contains(page.String(), `data-skeleton-kind="`+kind+`"`) {
				t.Errorf("got page without skeleton variant %q", kind)
			}
		})
	}

	if got := strings.Count(page.String(), "skeleton-block"); got < 20 {
		t.Errorf("got %d skeleton blocks, want at least 20", got)
	}
}
