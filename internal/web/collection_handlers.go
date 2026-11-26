package web

import (
	"errors"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/perfume"
	"perfumelog/internal/store"
	"perfumelog/ui/pages"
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
	renderPage(w, r, pages.Collection(data), http.StatusOK)
}

// parseFilter ignores unknown values, so an old bookmark still shows the inventory.
func parseFilter(r *http.Request) perfume.Filter {
	query := r.URL.Query()
	direction, _ := perfume.ParseValue(query.Get("direction"), perfume.Directions())
	fill, _ := perfume.ParseValue(query.Get("fill"), perfume.FillLevels())
	return perfume.Filter{Query: query.Get("q"), Direction: direction, Fill: fill}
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
	level, known := perfume.ParseValue(r.PostFormValue("fill_level"), perfume.FillLevels())
	if !known {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	err = s.perfumes.SetFillLevel(r.Context(), userID, id, level, time.Now().UTC())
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
