package web

import (
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/perfume"
	"perfumelog/internal/recommend"
	"perfumelog/ui/pages"
	"time"
)

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	perfumes, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	request := parseRequest(r, time.Now())
	data := pages.HomeData{Request: request, HasNoOne: len(perfumes) == 0}
	if request.Occasion != "" {
		data.Result = recommend.Recommend(perfumes, request)
	}
	renderPage(w, r, pages.Home(data), http.StatusOK)
}

// parseRequest ignores unknown values. The season follows the date unless the user picked one.
func parseRequest(r *http.Request, now time.Time) recommend.Request {
	query := r.URL.Query()
	occasion, _ := perfume.ParseValue(query.Get("occasion"), perfume.Occasions())
	daytime, _ := perfume.ParseValue(query.Get("daytime"), perfume.Daytimes())
	direction, _ := perfume.ParseValue(query.Get("direction"), perfume.Directions())
	season, chosen := perfume.ParseValue(query.Get("season"), perfume.Seasons())
	if !chosen {
		season = recommend.SeasonAt(now)
	}
	return recommend.Request{Occasion: occasion, Daytime: daytime, Direction: direction, Season: season}
}
