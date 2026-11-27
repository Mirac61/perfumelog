package web

import (
	"errors"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/perfume"
	"perfumelog/internal/store"
	"perfumelog/ui/pages"
	"strconv"
	"strings"
	"time"
)

func (s *Server) collection(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	perfumes, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	filter := parseFilter(r)
	data := pages.CollectionData{
		Summary:  perfume.Summarize(perfumes),
		Filter:   filter,
		HasNoOne: len(perfumes) == 0,
	}
	// shortcut: filtert alle Parfüms im Speicher, bei ein paar tausend in SQL verlegen.
	for _, item := range perfumes {
		if filter.Matches(item) {
			data.Shown = append(data.Shown, item)
		}
	}
	perfume.SortPerfumes(data.Shown, filter.EffectiveSort())
	renderPage(w, r, pages.Collection(data), http.StatusOK)
}

// parseFilter ignores unknown values, so an old bookmark still shows the inventory.
func parseFilter(r *http.Request) perfume.Filter {
	query := r.URL.Query()
	direction, _ := perfume.ParseValue(query.Get("direction"), perfume.Directions())
	fill, _ := perfume.ParseValue(query.Get("fill"), perfume.FillLevels())
	sortOrder, _ := perfume.ParseValue(query.Get("sort"), perfume.SortOrders())
	return perfume.Filter{Query: query.Get("q"), Direction: direction, Fill: fill, Sort: sortOrder}
}

func (s *Server) perfumeFillLevel(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := perfumeID(r)
	if err != nil {
		notFound(w, r)
		return
	}
	if err := parseForm(w, r); err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	hasLevel := r.PostForm.Has("fill_level")
	hasRemaining := r.PostForm.Has("remaining_ml")
	if hasLevel == hasRemaining {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	if hasRemaining {
		s.saveRemainingML(w, r, userID, id)
		return
	}

	level, known := perfume.ParseValue(r.PostFormValue("fill_level"), perfume.FillLevels())
	if !known {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	err = s.perfumes.SetFillLevel(r.Context(), userID, id, level, nil, time.Now().UTC())
	if errors.Is(err, store.ErrNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	http.Redirect(w, r, perfumePath(id), http.StatusSeeOther) //nolint:gosec // Pfad aus fester Vorsilbe und Zahl
}

func (s *Server) saveRemainingML(w http.ResponseWriter, r *http.Request, userID, id int64) {
	rawValue := strings.TrimSpace(r.PostFormValue("remaining_ml"))
	if rawValue == "" {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}
	remaining, err := strconv.Atoi(rawValue)
	if err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	existing, err := s.perfumes.Get(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	existing.SetRemaining(&remaining)
	if err := existing.Validate(); err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	if err := s.perfumes.SetFillLevel(r.Context(), userID, id, existing.FillLevel, existing.RemainingML, time.Now().UTC()); err != nil {
		s.internalError(w, r, err)
		return
	}
	http.Redirect(w, r, perfumePath(id), http.StatusSeeOther) //nolint:gosec // Pfad aus fester Vorsilbe und Zahl
}
