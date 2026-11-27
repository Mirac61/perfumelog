package recommend

import (
	"perfumelog/internal/perfume"
	"slices"
	"testing"
	"time"
)

func level(value int) *int { return &value }

func tagged(kind perfume.TagKind, value string) perfume.Perfume {
	return perfume.Perfume{Name: "Duft", Tags: []perfume.Tag{{Kind: kind, Value: value}}}
}

// One case for every row of the table in docs/plan.md, plus its borders.
func TestPointRules(t *testing.T) {
	sillage := func(value int) perfume.Perfume { return perfume.Perfume{OwnSillage: level(value)} }
	longevity := func(value int) perfume.Perfume { return perfume.Perfume{OwnLongevity: level(value)} }

	cases := []struct {
		name    string
		item    perfume.Perfume
		request Request
		points  int
		reasons []string
	}{
		{name: "occasion", item: tagged(perfume.TagKindOccasion, "daily"), request: Request{Occasion: perfume.OccasionDaily}, points: 3, reasons: []string{"Alltag"}},
		{name: "direction", item: tagged(perfume.TagKindDirection, "woody"), request: Request{Direction: perfume.DirectionWoody}, points: 3, reasons: []string{"holzig"}},
		{name: "season", item: tagged(perfume.TagKindSeason, "autumn"), request: Request{Season: perfume.SeasonAutumn}, points: 2, reasons: []string{"Herbst"}},
		{name: "daytime", item: tagged(perfume.TagKindDaytime, "evening"), request: Request{Daytime: perfume.DaytimeEvening}, points: 1, reasons: []string{"Abend"}},
		{name: "work with sillage 1", item: sillage(1), request: Request{Occasion: perfume.OccasionWork}, points: 1, reasons: []string{"Sillage hautnah"}},
		{name: "work with sillage 3", item: sillage(3), request: Request{Occasion: perfume.OccasionWork}, points: 1, reasons: []string{"Sillage mittel"}},
		{name: "work with sillage 4", item: sillage(4), request: Request{Occasion: perfume.OccasionWork}},
		{name: "date with sillage 3", item: sillage(3), request: Request{Occasion: perfume.OccasionDate}, points: 1, reasons: []string{"Sillage mittel"}},
		{name: "date with sillage 2", item: sillage(2), request: Request{Occasion: perfume.OccasionDate}},
		{name: "date with sillage 4", item: sillage(4), request: Request{Occasion: perfume.OccasionDate}},
		{name: "date with longevity 4", item: longevity(4), request: Request{Occasion: perfume.OccasionDate}, points: 1, reasons: []string{"hält lang"}},
		{name: "date with longevity 3", item: longevity(3), request: Request{Occasion: perfume.OccasionDate}},
		{name: "going out with sillage 4", item: sillage(4), request: Request{Occasion: perfume.OccasionGoingOut}, points: 1, reasons: []string{"Sillage stark"}},
		{name: "going out with sillage 3", item: sillage(3), request: Request{Occasion: perfume.OccasionGoingOut}},
		{name: "going out with longevity 5", item: longevity(5), request: Request{Occasion: perfume.OccasionGoingOut}, points: 1, reasons: []string{"hält sehr lang"}},
		{name: "sport with sillage 2", item: sillage(2), request: Request{Occasion: perfume.OccasionSport}, points: 1, reasons: []string{"Sillage leicht"}},
		{name: "sport with sillage 3", item: sillage(3), request: Request{Occasion: perfume.OccasionSport}},
		{name: "daily ignores sillage", item: sillage(2), request: Request{Occasion: perfume.OccasionDaily}},
		{name: "festive ignores longevity", item: longevity(5), request: Request{Occasion: perfume.OccasionFestive}},
		{name: "listed value counts without an own one", item: perfume.Perfume{ListedSillage: level(2)}, request: Request{Occasion: perfume.OccasionSport}, points: 1, reasons: []string{"Sillage leicht"}},
		{name: "own value beats the listed one", item: perfume.Perfume{ListedSillage: level(2), OwnSillage: level(5)}, request: Request{Occasion: perfume.OccasionSport}},
		{name: "nothing known gives nothing", item: perfume.Perfume{}, request: Request{Occasion: perfume.OccasionSport}},
		{
			name: "all-rounder counts three occasions plus season",
			item: perfume.Perfume{Tags: []perfume.Tag{
				{Kind: perfume.TagKindOccasion, Value: "work"},
				{Kind: perfume.TagKindOccasion, Value: "daily"},
				{Kind: perfume.TagKindOccasion, Value: "date"},
				{Kind: perfume.TagKindSeason, Value: "autumn"},
			}},
			request: Request{Season: perfume.SeasonAutumn},
			points:  5,
			reasons: []string{"3 Anlässe", "Herbst"},
		},
		{
			name:    "all-rounder singular reason for one occasion",
			item:    tagged(perfume.TagKindOccasion, "daily"),
			request: Request{},
			points:  1,
			reasons: []string{"1 Anlass"},
		},
		{
			name:    "favorite gets bonus when something already fits",
			item:    perfume.Perfume{Liking: level(5), Tags: []perfume.Tag{{Kind: perfume.TagKindSeason, Value: "autumn"}}},
			request: Request{Season: perfume.SeasonAutumn},
			points:  3,
			reasons: []string{"Herbst", "Favorit"},
		},
		{
			name:    "favorite gets zero points when nothing fits",
			item:    perfume.Perfume{Liking: level(5)},
			request: Request{Occasion: perfume.OccasionSport},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			points, reasons := score(testCase.item, testCase.request)
			if points != testCase.points {
				t.Errorf("got %d points, want %d", points, testCase.points)
			}
			if !slices.Equal(reasons, testCase.reasons) {
				t.Errorf("got reasons %q, want %q", reasons, testCase.reasons)
			}
		})
	}
}

func candidate(name string, liking *int, seasons ...string) perfume.Perfume {
	item := perfume.Perfume{Name: name, Liking: liking, FillLevel: perfume.FillLevelFull}
	for _, season := range seasons {
		item.Tags = append(item.Tags, perfume.Tag{Kind: perfume.TagKindSeason, Value: season})
	}
	return item
}

func suggestedNames(result Result) []string {
	var names []string
	for _, suggestion := range result.Suggestions {
		names = append(names, suggestion.Perfume.Name)
	}
	return names
}

func TestRecommendRanking(t *testing.T) {
	empty := candidate("Leer", level(5), "winter")
	empty.FillLevel = perfume.FillLevelEmpty
	strong := candidate("Stark", nil, "winter")
	strong.Tags = append(strong.Tags, perfume.Tag{Kind: perfume.TagKindOccasion, Value: "date"})
	request := Request{Occasion: perfume.OccasionDate, Season: perfume.SeasonWinter}

	cases := []struct {
		name     string
		perfumes []perfume.Perfume
		want     []string
	}{
		{name: "more points first", perfumes: []perfume.Perfume{candidate("Schwach", level(5), "winter"), strong}, want: []string{"Stark", "Schwach"}},
		{name: "empty bottles are out", perfumes: []perfume.Perfume{empty}},
		{name: "no points, no suggestion", perfumes: []perfume.Perfume{candidate("Sommer", level(5), "summer")}},
		{
			name:     "tie: liking, then no rating last",
			perfumes: []perfume.Perfume{candidate("Ohne", nil, "winter"), candidate("Zwei", level(2), "winter"), candidate("Vier", level(4), "winter")},
			want:     []string{"Vier", "Zwei", "Ohne"},
		},
		{
			name:     "tie: then the name",
			perfumes: []perfume.Perfume{candidate("zeta", nil, "winter"), candidate("Alpha", nil, "winter")},
			want:     []string{"Alpha", "zeta"},
		},
		{
			name: "best three only",
			perfumes: []perfume.Perfume{
				candidate("A", nil, "winter"), candidate("B", nil, "winter"), candidate("C", nil, "winter"), candidate("D", nil, "winter"),
			},
			want: []string{"A", "B", "C"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := suggestedNames(Recommend(testCase.perfumes, request)); !slices.Equal(got, testCase.want) {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}

	t.Run("all-rounder includes perfume with zero points while chosen occasion excludes it", func(t *testing.T) {
		untagged := perfume.Perfume{Name: "Pur", FillLevel: perfume.FillLevelFull}

		allRounder := Recommend([]perfume.Perfume{untagged}, Request{})
		if len(allRounder.Suggestions) != 1 || allRounder.Suggestions[0].Points != 0 || len(allRounder.Suggestions[0].Reasons) != 0 {
			t.Errorf("got %+v, want Pur with 0 points and no reasons", allRounder.Suggestions)
		}

		daily := Recommend([]perfume.Perfume{untagged}, Request{Occasion: perfume.OccasionDaily})
		if len(daily.Suggestions) != 0 {
			t.Errorf("got %v, want no suggestions for daily", suggestedNames(daily))
		}
	})

	t.Run("daily seed rotates tied perfumes deterministically", func(t *testing.T) {
		pool := []perfume.Perfume{
			candidate("Alpha", nil, "winter"),
			candidate("Beta", nil, "winter"),
			candidate("Gamma", nil, "winter"),
			candidate("Delta", nil, "winter"),
			candidate("Epsilon", nil, "winter"),
		}

		dayOne := suggestedNames(Recommend(pool, Request{Occasion: perfume.OccasionDate, Season: perfume.SeasonWinter, Seed: "2026-11-27"}))
		dayOneAgain := suggestedNames(Recommend(pool, Request{Occasion: perfume.OccasionDate, Season: perfume.SeasonWinter, Seed: "2026-11-27"}))
		dayTwo := suggestedNames(Recommend(pool, Request{Occasion: perfume.OccasionDate, Season: perfume.SeasonWinter, Seed: "2026-11-28"}))

		if !slices.Equal(dayOne, dayOneAgain) {
			t.Errorf("got %v and %v on same day, want stable order", dayOne, dayOneAgain)
		}
		if slices.Equal(dayOne, dayTwo) {
			t.Errorf("got same order %v on two seeds, want rotation", dayOne)
		}
	})
}

func TestRecommendSaysWhenTheDirectionIsMissing(t *testing.T) {
	woody := tagged(perfume.TagKindDirection, "woody")
	emptyWoody := woody
	emptyWoody.FillLevel = perfume.FillLevelEmpty

	cases := []struct {
		name      string
		perfumes  []perfume.Perfume
		direction perfume.Direction
		want      bool
	}{
		{name: "in the collection", perfumes: []perfume.Perfume{woody}, direction: perfume.DirectionWoody},
		{name: "not in the collection", perfumes: []perfume.Perfume{woody}, direction: perfume.DirectionFloral, want: true},
		{name: "only in an empty bottle", perfumes: []perfume.Perfume{emptyWoody}, direction: perfume.DirectionWoody, want: true},
		{name: "no direction wanted", perfumes: []perfume.Perfume{woody}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := Recommend(testCase.perfumes, Request{Direction: testCase.direction}).DirectionMissing
			if got != testCase.want {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSeasonAt(t *testing.T) {
	want := map[time.Month]perfume.Season{
		time.January: perfume.SeasonWinter, time.February: perfume.SeasonWinter, time.March: perfume.SeasonSpring,
		time.April: perfume.SeasonSpring, time.May: perfume.SeasonSpring, time.June: perfume.SeasonSummer,
		time.July: perfume.SeasonSummer, time.August: perfume.SeasonSummer, time.September: perfume.SeasonAutumn,
		time.October: perfume.SeasonAutumn, time.November: perfume.SeasonAutumn, time.December: perfume.SeasonWinter,
	}

	for month, season := range want {
		t.Run(month.String(), func(t *testing.T) {
			if got := SeasonAt(time.Date(2026, month, 1, 12, 0, 0, 0, time.UTC)); got != season {
				t.Errorf("got %q, want %q", got, season)
			}
		})
	}
}
