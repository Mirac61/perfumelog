package source

import (
	"perfumelog/internal/perfume"
	"slices"
	"strings"
)

// Answers from a source are foreign input, so their size is limited.
const (
	MaxTextLength    = 200
	MaxNotesPerLayer = 40
)

func Text(value string) string {
	runes := []rune(strings.TrimSpace(value))
	return string(runes[:min(len(runes), MaxTextLength)])
}

func Year(year int) int {
	if year < 1800 || year > 2100 {
		return 0
	}
	return year
}

func Concentration(value string) perfume.Concentration {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "eau de toilette":
		return perfume.ConcentrationEDT
	case "eau de parfum":
		return perfume.ConcentrationEDP
	case "parfum":
		return perfume.ConcentrationParfum
	case "eau de cologne":
		return perfume.ConcentrationEDC
	case "extrait", "extrait de parfum":
		return perfume.ConcentrationExtrait
	}
	return ""
}

func Notes(layer perfume.Layer, names []string) []perfume.Note {
	var notes []perfume.Note
	for _, name := range names {
		// The form separates notes with commas, so a name must not contain one.
		name = Text(strings.Join(strings.Fields(strings.ReplaceAll(name, ",", " ")), " "))
		if name == "" || len(notes) == MaxNotesPerLayer {
			continue
		}
		notes = append(notes, perfume.Note{Layer: layer, Name: name})
	}
	return notes
}

// The table from docs/datenquellen.md.
var directionWords = map[string]perfume.Direction{
	"citrus": perfume.DirectionCitrusFresh, "fresh": perfume.DirectionCitrusFresh,
	"aquatic": perfume.DirectionAquatic, "marine": perfume.DirectionAquatic, "ozonic": perfume.DirectionAquatic,
	"green": perfume.DirectionGreenAromatic, "aromatic": perfume.DirectionGreenAromatic, "herbal": perfume.DirectionGreenAromatic,
	"floral": perfume.DirectionFloral, "white floral": perfume.DirectionFloral, "rose": perfume.DirectionFloral,
	"fruity": perfume.DirectionFruity, "tropical": perfume.DirectionFruity,
	"woody": perfume.DirectionWoody,
	"spicy": perfume.DirectionSpicy, "warm spicy": perfume.DirectionSpicy, "fresh spicy": perfume.DirectionSpicy,
	"sweet": perfume.DirectionSweetGourmand, "gourmand": perfume.DirectionSweetGourmand,
	"vanilla": perfume.DirectionSweetGourmand, "caramel": perfume.DirectionSweetGourmand,
	"amber": perfume.DirectionAmber, "balsamic": perfume.DirectionAmber, "oriental": perfume.DirectionAmber,
	"leather": perfume.DirectionLeather,
	"smoky":   perfume.DirectionSmoky, "smoke": perfume.DirectionSmoky, "tobacco": perfume.DirectionSmoky,
	"oud":     perfume.DirectionOud,
	"powdery": perfume.DirectionPowderyMusk, "musk": perfume.DirectionPowderyMusk, "musky": perfume.DirectionPowderyMusk,
}

// Directions suggests scent directions for the words of a source. Unknown words are ignored.
func Directions(words []string) []perfume.Direction {
	var directions []perfume.Direction
	for _, word := range words {
		direction, known := directionWords[strings.ToLower(strings.TrimSpace(word))]
		if known && !slices.Contains(directions, direction) {
			directions = append(directions, direction)
		}
	}
	return directions
}
