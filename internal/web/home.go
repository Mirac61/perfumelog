package web

import (
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/perfume"
	"perfumelog/internal/recommend"
	"perfumelog/ui/pages"
	"strconv"
	"time"
)

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	perfumes, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	now := time.Now()
	request, shuffle := parseRequest(r, now)
	data := pages.HomeData{Request: request, Shuffle: shuffle, HasNoOne: len(perfumes) == 0}
	if !data.HasNoOne {
		data.Result = recommend.Recommend(perfumes, request)
	}
	renderPage(w, r, pages.Home(data), http.StatusOK)
}

// parseRequest ignores unknown values. The season follows the date unless the user picked one.
func parseRequest(r *http.Request, now time.Time) (recommend.Request, int) {
	query := r.URL.Query()
	occasion, _ := perfume.ParseValue(query.Get("occasion"), perfume.Occasions())
	daytime, _ := perfume.ParseValue(query.Get("daytime"), perfume.Daytimes())
	direction, _ := perfume.ParseValue(query.Get("direction"), perfume.Directions())
	season, chosen := perfume.ParseValue(query.Get("season"), perfume.Seasons())
	if !chosen {
		season = recommend.SeasonAt(now)
	}
	shuffle := parseShuffle(query.Get("shuffle"))
	seed := now.Format("2006-01-02")
	if shuffle > 0 {
		seed += "#" + strconv.Itoa(shuffle)
	}
	return recommend.Request{
		Occasion:  occasion,
		Daytime:   daytime,
		Direction: direction,
		Season:    season,
		Seed:      seed,
	}, shuffle
}

func parseShuffle(raw string) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 || value > 99 {
		return 0
	}
	return value
}
