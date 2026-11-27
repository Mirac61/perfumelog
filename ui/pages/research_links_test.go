package pages

import (
	"perfumelog/internal/perfume"
	"strings"
	"testing"
)

func TestResearchURL(t *testing.T) {
	base := perfume.Perfume{Brand: "Hermès", Name: "Terre d'Hermès"}

	cases := []struct {
		name       string
		reference  string
		site       researchSite
		wantTarget string
		wantDirect bool
	}{
		{
			name:       "fragrantica search without reference url",
			site:       fragranticaSite,
			wantTarget: "https://www.fragrantica.com/search/?query=Herm%C3%A8s+Terre+d%27Herm%C3%A8s",
			wantDirect: false,
		},
		{
			name:       "parfumo search via duckduckgo site filter without reference url",
			site:       parfumoSite,
			wantTarget: "https://duckduckgo.com/?q=site%3Aparfumo.de+Herm%C3%A8s+Terre+d%27Herm%C3%A8s",
			wantDirect: false,
		},
		{
			name:       "saved parfumo.de url opens directly for parfumo",
			reference:  "https://www.parfumo.de/Parfums/Hermes/Terre_dHermes",
			site:       parfumoSite,
			wantTarget: "https://www.parfumo.de/Parfums/Hermes/Terre_dHermes",
			wantDirect: true,
		},
		{
			name:       "saved parfumo.de url still searches on fragrantica",
			reference:  "https://www.parfumo.de/Parfums/Hermes/Terre_dHermes",
			site:       fragranticaSite,
			wantTarget: "https://www.fragrantica.com/search/?query=Herm%C3%A8s+Terre+d%27Herm%C3%A8s",
			wantDirect: false,
		},
		{
			name:       "saved parfumo.com url counts for parfumo",
			reference:  "https://parfumo.com/Perfumes/Hermes/Terre",
			site:       parfumoSite,
			wantTarget: "https://parfumo.com/Perfumes/Hermes/Terre",
			wantDirect: true,
		},
		{
			name:       "saved fragrantica.com url opens directly",
			reference:  "https://www.fragrantica.com/perfume/Hermes/Terre-d-Hermes-Parfum-8282.html",
			site:       fragranticaSite,
			wantTarget: "https://www.fragrantica.com/perfume/Hermes/Terre-d-Hermes-Parfum-8282.html",
			wantDirect: true,
		},
		{
			name:       "saved fragrantica.de url counts for fragrantica",
			reference:  "https://www.fragrantica.de/parfum/Hermes/Terre-17.html",
			site:       fragranticaSite,
			wantTarget: "https://www.fragrantica.de/parfum/Hermes/Terre-17.html",
			wantDirect: true,
		},
		{
			name:       "spoofed subdomain parfumo.de.example.org falls back to search",
			reference:  "https://parfumo.de.example.org/x",
			site:       parfumoSite,
			wantTarget: "https://duckduckgo.com/?q=site%3Aparfumo.de+Herm%C3%A8s+Terre+d%27Herm%C3%A8s",
			wantDirect: false,
		},
		{
			name:       "lookalike domain notparfumo.de falls back to search",
			reference:  "https://notparfumo.de/x",
			site:       parfumoSite,
			wantTarget: "https://duckduckgo.com/?q=site%3Aparfumo.de+Herm%C3%A8s+Terre+d%27Herm%C3%A8s",
			wantDirect: false,
		},
		{
			name:       "domain in query string example.org/?u=parfumo.de falls back to search",
			reference:  "https://example.org/?u=parfumo.de",
			site:       parfumoSite,
			wantTarget: "https://duckduckgo.com/?q=site%3Aparfumo.de+Herm%C3%A8s+Terre+d%27Herm%C3%A8s",
			wantDirect: false,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			item := base
			item.ReferenceURL = testCase.reference

			gotTarget, gotDirect := researchURL(item, testCase.site)
			if gotTarget != testCase.wantTarget || gotDirect != testCase.wantDirect {
				t.Errorf("got (%q, %v), want (%q, %v)", gotTarget, gotDirect, testCase.wantTarget, testCase.wantDirect)
			}
		})
	}
}

func TestResearchLinksRows(t *testing.T) {
	t.Run("saved fragrantica link marks fragrantica direct and adds no third row", func(t *testing.T) {
		item := perfume.Perfume{
			Brand:        "Hermès",
			Name:         "Terre",
			ReferenceURL: "https://www.fragrantica.com/perfume/Hermes/Terre-8282.html",
		}

		html := render(t, researchLinks(item))

		for _, part := range []string{"Parfumo", "Dort suchen", "Fragrantica", "Gespeicherte Seite öffnen", `rel="noopener noreferrer"`} {
			if !strings.Contains(html, part) {
				t.Errorf("got %q, want %q in it", html, part)
			}
		}
		if got := strings.Count(html, "<a "); got != 2 {
			t.Errorf("got %d links, want 2", got)
		}
	})

	t.Run("third-party reference url renders third row with hostname", func(t *testing.T) {
		item := perfume.Perfume{
			Brand:        "Hermès",
			Name:         "Terre",
			ReferenceURL: "https://shop.example.org/terre",
		}

		html := render(t, researchLinks(item))

		if !strings.Contains(html, "shop.example.org") {
			t.Errorf("got %q, want hostname shop.example.org", html)
		}
		if got := strings.Count(html, "<a "); got != 3 {
			t.Errorf("got %d links, want 3", got)
		}
	})
}
