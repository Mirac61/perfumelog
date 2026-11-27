// Package recommend answers "Was trage ich?" with the rules from docs/plan.md.
package recommend

import (
	"cmp"
	"hash/fnv"
	"perfumelog/internal/perfume"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	allRounderPoints = 1
	occasionPoints   = 3
	directionPoints  = 3
	seasonPoints     = 2
	daytimePoints    = 1
	scalePoints      = 1
	favoritePoints   = 1
	favoriteLevel    = 5

	maxSuggestions = 3
)

// Request is what the user wants right now. An empty Occasion means all-rounder.
type Request struct {
	Occasion  perfume.Occasion
	Daytime   perfume.Daytime
	Direction perfume.Direction
	Season    perfume.Season
	Seed      string
}

type Suggestion struct {
	Perfume perfume.Perfume
	Points  int
	Reasons []string
}

type Result struct {
	Suggestions      []Suggestion
	MatchingCount    int
	DirectionMissing bool
}

func Recommend(perfumes []perfume.Perfume, request Request) Result {
	result := Result{DirectionMissing: request.Direction != ""}
	isAllRounder := request.Occasion == ""

	for _, item := range perfumes {
		if item.FillLevel == perfume.FillLevelEmpty {
			continue
		}
		if item.HasTag(perfume.TagKindDirection, string(request.Direction)) {
			result.DirectionMissing = false
		}
		points, reasons := score(item, request)
		if isAllRounder || points > 0 {
			result.Suggestions = append(result.Suggestions, Suggestion{Perfume: item, Points: points, Reasons: reasons})
		}
	}

	result.MatchingCount = len(result.Suggestions)
	slices.SortStableFunc(result.Suggestions, func(first, second Suggestion) int {
		return better(first, second, request.Seed)
	})
	result.Suggestions = result.Suggestions[:min(len(result.Suggestions), maxSuggestions)]
	return result
}

// better orders by points, then liking with "not rated" last, then daily seed (if given), then name.
func better(first, second Suggestion, seed string) int {
	return cmp.Or(
		cmp.Compare(second.Points, first.Points),
		cmp.Compare(likingOf(second.Perfume), likingOf(first.Perfume)),
		compareBySeed(first.Perfume, second.Perfume, seed),
		strings.Compare(strings.ToLower(first.Perfume.Name), strings.ToLower(second.Perfume.Name)),
	)
}

func compareBySeed(first, second perfume.Perfume, seed string) int {
	if seed == "" {
		return 0
	}
	return cmp.Compare(seedHash(seed, first), seedHash(seed, second))
}

func seedHash(seed string, item perfume.Perfume) uint64 {
	hasher := fnv.New64a()
	_, _ = hasher.Write([]byte(seed))
	_, _ = hasher.Write([]byte{0})
	_, _ = hasher.Write([]byte(strconv.FormatInt(item.ID, 10)))
	_, _ = hasher.Write([]byte{0})
	_, _ = hasher.Write([]byte(strings.ToLower(item.Name)))
	return hasher.Sum64()
}

func likingOf(item perfume.Perfume) int {
	if item.Liking == nil {
		return 0
	}
	return *item.Liking
}

func occasionCount(item perfume.Perfume) int {
	count := 0
	for _, tag := range item.Tags {
		if tag.Kind == perfume.TagKindOccasion {
			count++
		}
	}
	return count
}

func occasionCountReason(count int) string {
	if count == 1 {
		return "1 Anlass"
	}
	return strconv.Itoa(count) + " Anlässe"
}

func score(item perfume.Perfume, request Request) (int, []string) {
	points := 0
	var reasons []string
	add := func(worth int, reason string) {
		points += worth
		reasons = append(reasons, reason)
	}

	if request.Occasion == "" {
		if count := occasionCount(item); count > 0 {
			add(count*allRounderPoints, occasionCountReason(count))
		}
	} else if item.HasTag(perfume.TagKindOccasion, string(request.Occasion)) {
		add(occasionPoints, request.Occasion.Label())
	}
	if item.HasTag(perfume.TagKindDirection, string(request.Direction)) {
		add(directionPoints, request.Direction.Label())
	}
	if item.HasTag(perfume.TagKindSeason, string(request.Season)) {
		add(seasonPoints, request.Season.Label())
	}
	if item.HasTag(perfume.TagKindDaytime, string(request.Daytime)) {
		add(daytimePoints, request.Daytime.Label())
	}

	// The own rating counts, the listed one only without it.
	sillage := firstKnown(item.OwnSillage, item.ListedSillage)
	if sillageRules[request.Occasion].fits(sillage) {
		add(scalePoints, "Sillage "+perfume.SillageLabel(sillage))
	}
	longevity := firstKnown(item.OwnLongevity, item.ListedLongevity)
	if longevityRules[request.Occasion].fits(longevity) {
		add(scalePoints, "hält "+perfume.LongevityLabel(longevity))
	}
	isFavorite := likingOf(item) == favoriteLevel
	if points > 0 && isFavorite {
		add(favoritePoints, "Favorit")
	}
	return points, reasons
}

// levelRange is the span of a scale that suits an occasion. The zero value suits nothing.
type levelRange struct{ lowest, highest int }

func (r levelRange) fits(level int) bool {
	return level > 0 && level >= r.lowest && level <= r.highest
}

var sillageRules = map[perfume.Occasion]levelRange{
	perfume.OccasionWork:     {lowest: 1, highest: 3},
	perfume.OccasionDate:     {lowest: 3, highest: 3},
	perfume.OccasionGoingOut: {lowest: 4, highest: 5},
	perfume.OccasionSport:    {lowest: 1, highest: 2},
}

var longevityRules = map[perfume.Occasion]levelRange{
	perfume.OccasionDate:     {lowest: 4, highest: 5},
	perfume.OccasionGoingOut: {lowest: 4, highest: 5},
}

// firstKnown returns 0 when neither level is set.
func firstKnown(own, listed *int) int {
	if own != nil {
		return *own
	}
	if listed != nil {
		return *listed
	}
	return 0
}

// SeasonAt follows the calendar: spring starts in March, winter in December.
func SeasonAt(date time.Time) perfume.Season {
	switch date.Month() {
	case time.March, time.April, time.May:
		return perfume.SeasonSpring
	case time.June, time.July, time.August:
		return perfume.SeasonSummer
	case time.September, time.October, time.November:
		return perfume.SeasonAutumn
	}
	return perfume.SeasonWinter
}
