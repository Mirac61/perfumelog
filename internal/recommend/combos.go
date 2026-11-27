package recommend

import (
	"cmp"
	"hash/fnv"
	"perfumelog/internal/perfume"
	"slices"
	"strconv"
)

const maxComboSuggestions = 2

// Combos selects up to 2 saved combos for the request.
// Only saved combos with rating >= 4 are considered.
func Combos(combos []perfume.Combo, request Request) []perfume.Combo {
	var matching []perfume.Combo

	for _, combo := range combos {
		if !comboMatches(combo, request) {
			continue
		}
		matching = append(matching, combo)
	}

	slices.SortStableFunc(matching, func(first, second perfume.Combo) int {
		return betterCombo(first, second, request.Seed)
	})

	return matching[:min(len(matching), maxComboSuggestions)]
}

func comboMatches(combo perfume.Combo, request Request) bool {
	// Only rating 4 or 5
	if combo.Rating == nil || *combo.Rating < 4 {
		return false
	}

	// If any bottle is empty, drop it
	if combo.FirstPerfume.FillLevel == perfume.FillLevelEmpty || combo.SecondPerfume.FillLevel == perfume.FillLevelEmpty {
		return false
	}

	// Occasion: if occasion is selected, combo must have it. Allrounder: all match.
	if request.Occasion != "" && !combo.HasTag(perfume.TagKindOccasion, string(request.Occasion)) {
		return false
	}

	// Season: if combo has seasons, current season must be among them. Without seasons, it matches always.
	comboSeasons := combo.Seasons()
	if len(comboSeasons) > 0 && request.Season != "" {
		if !slices.Contains(comboSeasons, request.Season) {
			return false
		}
	}

	// Direction: if direction selected, at least one of the two perfumes must have it.
	if request.Direction != "" {
		hasDirOne := combo.FirstPerfume.HasTag(perfume.TagKindDirection, string(request.Direction))
		hasDirTwo := combo.SecondPerfume.HasTag(perfume.TagKindDirection, string(request.Direction))
		if !hasDirOne && !hasDirTwo {
			return false
		}
	}

	// Daytime is ignored for combos.
	return true
}

func betterCombo(first, second perfume.Combo, seed string) int {
	ratingFirst := 0
	if first.Rating != nil {
		ratingFirst = *first.Rating
	}
	ratingSecond := 0
	if second.Rating != nil {
		ratingSecond = *second.Rating
	}

	return cmp.Or(
		cmp.Compare(ratingSecond, ratingFirst),
		compareComboBySeed(first, second, seed),
		cmp.Compare(first.ID, second.ID),
	)
}

func compareComboBySeed(first, second perfume.Combo, seed string) int {
	if seed == "" {
		return 0
	}
	return cmp.Compare(comboSeedHash(seed, first), comboSeedHash(seed, second))
}

func comboSeedHash(seed string, combo perfume.Combo) uint64 {
	hasher := fnv.New64a()
	_, _ = hasher.Write([]byte(seed))
	_, _ = hasher.Write([]byte{0})
	_, _ = hasher.Write([]byte(strconv.FormatInt(combo.ID, 10)))
	return hasher.Sum64()
}
