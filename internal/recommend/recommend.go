// Package recommend answers "Was trage ich?" with the rules from docs/plan.md.
package recommend

import (
	"cmp"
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

	maxSuggestions = 3
)

// Request is what the user wants right now. An empty Occasion means all-rounder.
type Request struct {
	Occasion  perfume.Occasion
	Daytime   perfume.Daytime
	Direction perfume.Direction
	Season    perfume.Season
}

type Suggestion struct {
	Perfume perfume.Perfume
	Points  int
	Reasons []string
}

type Result struct {
	Suggestions      []Suggestion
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

	slices.SortStableFunc(result.Suggestions, better)
	result.Suggestions = result.Suggestions[:min(len(result.Suggestions), maxSuggestions)]
	return result
}

// better orders by points, then liking with "not rated" last, then name.
func better(first, second Suggestion) int {
	return cmp.Or(
		cmp.Compare(second.Points, first.Points),
		cmp.Compare(likingOf(second.Perfume), likingOf(first.Perfume)),
		strings.Compare(strings.ToLower(first.Perfume.Name), strings.ToLower(second.Perfume.Name)),
	)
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
