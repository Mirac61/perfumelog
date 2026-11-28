package purchase

import (
	"cmp"
	"math"
	"perfumelog/internal/perfume"
	"slices"
)

const (
	noteWeight      = 60.0
	directionWeight = 25.0
	seasonWeight    = 10.0
	occasionWeight  = 5.0
)

func compareCollection(collection []perfume.Perfume, candidate perfume.Perfume) []Match {
	matches := make([]Match, 0, len(collection))
	for _, item := range collection {
		match, hasNoteComparison := compare(candidate, item)
		if hasNoteComparison {
			matches = append(matches, match)
		}
	}
	slices.SortStableFunc(matches, func(first, second Match) int {
		return cmp.Or(
			cmp.Compare(second.Score, first.Score),
			cmp.Compare(second.noteOverlap, first.noteOverlap),
			perfume.CompareText(first.Perfume.Name, second.Perfume.Name),
		)
	})
	return matches[:min(len(matches), maxMatches)]
}

func compare(candidate, owned perfume.Perfume) (Match, bool) {
	candidateNotes := canonicalNotes(candidate.Notes)
	ownedNotes := canonicalNotes(owned.Notes)
	noteOverlap, hasNoteComparison := overlapRatio(candidateNotes, ownedNotes)
	if !hasNoteComparison {
		return Match{}, false
	}

	candidateDirections := tagValues[perfume.Direction](candidate, perfume.TagKindDirection)
	ownedDirections := tagValues[perfume.Direction](owned, perfume.TagKindDirection)
	directionOverlap, directionsCompared := overlapRatio(candidateDirections, ownedDirections)
	candidateSeasons := tagValues[perfume.Season](candidate, perfume.TagKindSeason)
	ownedSeasons := tagValues[perfume.Season](owned, perfume.TagKindSeason)
	seasonOverlap, seasonsCompared := overlapRatio(candidateSeasons, ownedSeasons)
	candidateOccasions := tagValues[perfume.Occasion](candidate, perfume.TagKindOccasion)
	ownedOccasions := tagValues[perfume.Occasion](owned, perfume.TagKindOccasion)
	occasionOverlap, occasionsCompared := overlapRatio(candidateOccasions, ownedOccasions)

	points := noteOverlap * noteWeight
	availablePoints := noteWeight
	if directionsCompared {
		points += directionOverlap * directionWeight
		availablePoints += directionWeight
	}
	if seasonsCompared {
		points += seasonOverlap * seasonWeight
		availablePoints += seasonWeight
	}
	if occasionsCompared {
		points += occasionOverlap * occasionWeight
		availablePoints += occasionWeight
	}

	return Match{
		Perfume:          owned,
		Score:            int(math.Round(100 * points / availablePoints)),
		SharedNotes:      sharedNoteNames(candidate.Notes, ownedNotes),
		SharedDirections: sharedValues(candidateDirections, ownedDirections),
		SharedOccasions:  sharedValues(candidateOccasions, ownedOccasions),
		noteOverlap:      noteOverlap,
	}, true
}

func canonicalNotes(notes []perfume.Note) []string {
	canonical := make([]string, 0, len(notes))
	for _, note := range notes {
		name := canonicalNote(note.Name)
		if name != "" && !slices.Contains(canonical, name) {
			canonical = append(canonical, name)
		}
	}
	return canonical
}

func canonicalNote(name string) string {
	if normalizeText(name) == "" {
		return ""
	}
	return perfume.NoteKey(name)
}

func sharedNoteNames(candidateNotes []perfume.Note, ownedNotes []string) []string {
	var shared []string
	seen := map[string]bool{}
	for _, note := range candidateNotes {
		name := canonicalNote(note.Name)
		if seen[name] || !slices.Contains(ownedNotes, name) {
			continue
		}
		seen[name] = true
		shared = append(shared, note.Name)
	}
	return shared
}

func tagValues[T ~string](item perfume.Perfume, kind perfume.TagKind) []T {
	var values []T
	for _, tag := range item.Tags {
		if tag.Kind == kind {
			values = append(values, T(tag.Value))
		}
	}
	return values
}

func overlapRatio[T comparable](candidateValues, ownedValues []T) (float64, bool) {
	if len(candidateValues) == 0 || len(ownedValues) == 0 {
		return 0, false
	}
	unique := map[T]bool{}
	for _, value := range candidateValues {
		unique[value] = true
	}
	for _, value := range ownedValues {
		unique[value] = true
	}
	shared := len(sharedValues(candidateValues, ownedValues))
	return float64(shared) / float64(len(unique)), true
}

func sharedValues[T comparable](candidateValues, ownedValues []T) []T {
	var shared []T
	for _, value := range candidateValues {
		if slices.Contains(ownedValues, value) && !slices.Contains(shared, value) {
			shared = append(shared, value)
		}
	}
	return shared
}
