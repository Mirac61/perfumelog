// Package purchase compares a possible purchase with the owned collection.
package purchase

import (
	"perfumelog/internal/perfume"
	"slices"
	"strings"
)

const (
	maxMatches         = 3
	similarScore       = 55
	similarNoteOverlap = 0.4
	similarSharedNotes = 2
)

type Verdict string

const (
	VerdictGap               Verdict = "gap"
	VerdictGapSimilar        Verdict = "gap_similar"
	VerdictAddition          Verdict = "addition"
	VerdictSimilar           Verdict = "similar"
	VerdictRepurchase        Verdict = "repurchase"
	VerdictRepurchaseSimilar Verdict = "repurchase_similar"
	VerdictUnclear           Verdict = "unclear"
	VerdictOwned             Verdict = "owned"
)

func (v Verdict) Label() string {
	switch v {
	case VerdictGap:
		return "Kauf ist eher sinnvoll"
	case VerdictGapSimilar:
		return "Erst einen vorhandenen Duft dafür testen"
	case VerdictAddition:
		return "Kauf ist eher sinnvoll"
	case VerdictSimilar:
		return "Kauf ist eher nicht nötig"
	case VerdictRepurchase:
		return "Nachkauf kann sich lohnen"
	case VerdictRepurchaseSimilar:
		return "Eher einen leeren Duft nachkaufen"
	case VerdictOwned:
		return "Nicht nötig, schon vorhanden"
	default:
		return "Noch keine klare Einschätzung"
	}
}

type Match struct {
	Perfume          perfume.Perfume
	Score            int
	SharedNotes      []string
	SharedDirections []perfume.Direction
	SharedOccasions  []perfume.Occasion
	noteOverlap      float64
}

type Result struct {
	Verdict          Verdict
	MissingOccasions []perfume.Occasion
	Matches          []Match
	EmptyMatches     []Match
	EmptyMatch       *perfume.Perfume
}

func Check(collection []perfume.Perfume, candidate perfume.Draft, intendedOccasion perfume.Occasion) Result {
	available, empty := splitByAvailability(collection)
	if owns(available, candidate) {
		return Result{Verdict: VerdictOwned}
	}

	occasions := candidate.Occasions
	if intendedOccasion != "" {
		occasions = []perfume.Occasion{intendedOccasion}
	}
	candidateAsPerfume := candidatePerfume(candidate, occasions)
	result := Result{
		MissingOccasions: missingOccasions(available, occasions),
		Matches:          compareCollection(available, candidateAsPerfume),
		EmptyMatches:     compareCollection(empty, candidateAsPerfume),
		EmptyMatch:       findIdentity(empty, candidate),
	}
	if result.EmptyMatch != nil {
		result.Verdict = VerdictRepurchase
		return result
	}
	if len(result.EmptyMatches) > 0 && isSimilar(result.EmptyMatches[0]) {
		result.Verdict = VerdictRepurchaseSimilar
		return result
	}
	if len(result.MissingOccasions) > 0 {
		result.Verdict = VerdictGap
		if len(result.Matches) > 0 && isSimilar(result.Matches[0]) {
			result.Verdict = VerdictGapSimilar
		}
		return result
	}
	if len(result.Matches) == 0 {
		result.Verdict = VerdictUnclear
		return result
	}

	best := result.Matches[0]
	if best.Score < similarScore {
		result.Verdict = VerdictAddition
		return result
	}
	if !isSimilar(best) {
		result.Verdict = VerdictUnclear
		return result
	}
	result.Verdict = VerdictSimilar
	return result
}

func isSimilar(match Match) bool {
	if match.Score < similarScore {
		return false
	}
	if match.noteOverlap < similarNoteOverlap {
		return false
	}
	return len(match.SharedNotes) >= similarSharedNotes
}

func splitByAvailability(collection []perfume.Perfume) (available, empty []perfume.Perfume) {
	for _, item := range collection {
		if item.FillLevel == perfume.FillLevelEmpty {
			empty = append(empty, item)
			continue
		}
		available = append(available, item)
	}
	return available, empty
}

func owns(collection []perfume.Perfume, candidate perfume.Draft) bool {
	return findIdentity(collection, candidate) != nil
}

func findIdentity(collection []perfume.Perfume, candidate perfume.Draft) *perfume.Perfume {
	for index := range collection {
		item := collection[index]
		if SameIdentity(item.Name, item.Brand, candidate.Name, candidate.Brand) {
			return &item
		}
	}
	return nil
}

func SameIdentity(firstName, firstBrand, secondName, secondBrand string) bool {
	return normalizeText(firstName) == normalizeText(secondName) && normalizeText(firstBrand) == normalizeText(secondBrand)
}

func ExactMatch(query, name, brand string) bool {
	normalizedQuery := normalizeText(query)
	return normalizedQuery == normalizeText(name) ||
		normalizedQuery == normalizeText(brand+" "+name) ||
		normalizedQuery == normalizeText(name+" "+brand)
}

func normalizeText(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(value)), " ")
}

func missingOccasions(collection []perfume.Perfume, candidateOccasions []perfume.Occasion) []perfume.Occasion {
	var missing []perfume.Occasion
	for _, occasion := range candidateOccasions {
		covered := slices.ContainsFunc(collection, func(item perfume.Perfume) bool {
			return item.HasTag(perfume.TagKindOccasion, string(occasion))
		})
		if !covered && !slices.Contains(missing, occasion) {
			missing = append(missing, occasion)
		}
	}
	return missing
}

func candidatePerfume(candidate perfume.Draft, occasions []perfume.Occasion) perfume.Perfume {
	item := perfume.Perfume{
		Name:            candidate.Name,
		Brand:           candidate.Brand,
		Notes:           candidate.Notes,
		ListedSillage:   candidate.ListedSillage,
		ListedLongevity: candidate.ListedLongevity,
	}
	for _, direction := range candidate.Directions {
		item.Tags = append(item.Tags, perfume.Tag{Kind: perfume.TagKindDirection, Value: string(direction)})
	}
	for _, season := range candidate.Seasons {
		item.Tags = append(item.Tags, perfume.Tag{Kind: perfume.TagKindSeason, Value: string(season)})
	}
	for _, occasion := range occasions {
		item.Tags = append(item.Tags, perfume.Tag{Kind: perfume.TagKindOccasion, Value: string(occasion)})
	}
	return item
}
