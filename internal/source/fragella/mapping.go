package fragella

import (
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"slices"
	"strconv"
)

type fragrance struct {
	ID           string    `json:"_id"`
	Name         string    `json:"Name"`
	Brand        string    `json:"Brand"`
	Year         string    `json:"Year"`
	OilType      string    `json:"OilType"`
	ImageURL     string    `json:"Image URL"`
	Longevity    string    `json:"Longevity"`
	Sillage      string    `json:"Sillage"`
	GeneralNotes []string  `json:"General Notes"`
	MainAccords  []string  `json:"Main Accords"`
	Seasons      []ranking `json:"Season Ranking"`
	Occasions    []ranking `json:"Occasion Ranking"`
	Notes        struct {
		Top    []note `json:"Top"`
		Middle []note `json:"Middle"`
		Base   []note `json:"Base"`
	} `json:"Notes"`
}

type ranking struct {
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

type note struct {
	Name string `json:"name"`
}

// The words on both scales, from weakest to strongest.
var (
	longevityWords = []string{"Poor", "Weak", "Moderate", "Long Lasting", "Very Long Lasting"}
	sillageWords   = []string{"Intimate", "Soft", "Moderate", "Strong", "Enormous"}
)

var seasonNames = map[string]perfume.Season{
	"spring": perfume.SeasonSpring, "summer": perfume.SeasonSummer,
	"fall": perfume.SeasonAutumn, "winter": perfume.SeasonWinter,
}

var occasionNames = map[string]perfume.Occasion{
	"professional": perfume.OccasionWork, "casual": perfume.OccasionDaily, "night out": perfume.OccasionGoingOut,
}

func (f fragrance) draft() perfume.Draft {
	year, err := strconv.Atoi(f.Year)
	if err != nil {
		year = 0
	}
	return perfume.Draft{
		Name:            source.Text(f.Name),
		Brand:           source.Text(f.Brand),
		Concentration:   source.Concentration(f.OilType),
		ReleaseYear:     source.Year(year),
		Notes:           f.notes(),
		Directions:      source.Directions(f.MainAccords[:min(len(f.MainAccords), 3)]),
		Seasons:         suggestedSeasons(f.Seasons),
		Occasions:       strongestOccasion(f.Occasions),
		ListedSillage:   level(f.Sillage, sillageWords),
		ListedLongevity: level(f.Longevity, longevityWords),
		ImageURL:        f.ImageURL,
	}
}

func (f fragrance) notes() []perfume.Note {
	notes := slices.Concat(
		source.Notes(perfume.LayerTop, names(f.Notes.Top)),
		source.Notes(perfume.LayerHeart, names(f.Notes.Middle)),
		source.Notes(perfume.LayerBase, names(f.Notes.Base)),
	)
	if len(notes) == 0 {
		return source.Notes(perfume.LayerUnsorted, f.GeneralNotes)
	}
	return notes
}

func names(notes []note) []string {
	result := make([]string, 0, len(notes))
	for _, entry := range notes {
		result = append(result, entry.Name)
	}
	return result
}

func level(word string, scale []string) *int {
	index := slices.Index(scale, word)
	if index < 0 {
		return nil
	}
	value := index + 1
	return &value
}

// Suggested is every season with at least half of the highest score.
func suggestedSeasons(rankings []ranking) []perfume.Season {
	highest := 0.0
	for _, entry := range rankings {
		highest = max(highest, entry.Score)
	}

	var seasons []perfume.Season
	for _, entry := range rankings {
		season, known := seasonNames[entry.Name]
		if known && highest > 0 && entry.Score >= highest/2 {
			seasons = append(seasons, season)
		}
	}
	return seasons
}

func strongestOccasion(rankings []ranking) []perfume.Occasion {
	var strongest ranking
	for _, entry := range rankings {
		if entry.Score > strongest.Score {
			strongest = entry
		}
	}
	occasion, known := occasionNames[strongest.Name]
	if !known {
		return nil
	}
	return []perfume.Occasion{occasion}
}
