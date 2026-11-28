package pages

import (
	"perfumelog/internal/perfume"
	"perfumelog/internal/purchase"
	"strings"
	"testing"
)

func TestPurchaseResultStatesTheDecisionAndReason(t *testing.T) {
	data := PurchaseResultData{
		Candidate: perfume.Draft{
			Name: "Musc Ravageur", Brand: "Frederic Malle",
			Notes: []perfume.Note{
				{Layer: perfume.LayerTop, Name: "Bergamot"},
				{Layer: perfume.LayerHeart, Name: "Lavender"},
				{Layer: perfume.LayerBase, Name: "Musk"},
			},
			Directions: []perfume.Direction{perfume.DirectionPowderyMusk, perfume.DirectionCitrusFresh, perfume.DirectionWoody},
			Seasons:    []perfume.Season{perfume.SeasonSpring, perfume.SeasonSummer, perfume.SeasonAutumn},
		},
		Searched: perfume.SourceScento,
		Assessment: purchase.Result{
			Verdict: purchase.VerdictAddition,
			Matches: []purchase.Match{{
				Perfume:          perfume.Perfume{ID: 7, Name: "Cedrat Boise"},
				Score:            34,
				SharedNotes:      []string{"Bergamot", "Vanilla", "Musk", "Sandalwood"},
				SharedDirections: []perfume.Direction{perfume.DirectionCitrusFresh},
			}},
		},
	}

	var output strings.Builder
	if err := PurchaseResult(data).Render(t.Context(), &output); err != nil {
		t.Fatalf("render purchase result: %v", err)
	}
	html := output.String()
	for _, want := range []string{
		"Direkte Einschätzung",
		"Kauf ist eher sinnvoll",
		"Cedrat Boise ist mit 34/100 am nächsten",
		"eigenes Profil",
		"Ab 55/100 und mindestens zwei gemeinsamen Noten",
		"purchase-verdict-positive",
		"bg-direction-citrus-fresh",
		"size-7",
		"size-3.5",
		"Kopfnote",
		"Herznote",
		"Basisnote",
		"/assets/notes/bergamot.jpg",
		"lucide-sprout",
		"lucide-sun",
		"lucide-leaf",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("got result without %q", want)
		}
	}
}
