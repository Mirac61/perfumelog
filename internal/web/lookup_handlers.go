package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"perfumelog/ui/pages"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	minQueryLength = 3
	maxQueryLength = 100

	// The quota line is a nice extra, it must not hold up the form.
	usageTimeout = 3 * time.Second

	noticeExpired   = "Die Treffer sind abgelaufen. Such noch einmal."
	noticeNoDetails = "Zu diesem Treffer gibt es keine Details. Name und Marke sind eingetragen, ergänze den Rest selbst."
	noticeLoadError = "Die Details ließen sich nicht laden. Name und Marke sind eingetragen, ergänze den Rest selbst."
	noticeOwned     = "Dieses Parfüm hast du schon in deiner Sammlung."
)

func (s *Server) perfumeForm(w http.ResponseWriter, r *http.Request) {
	data := pages.PerfumeFormData{}
	if resultID := r.URL.Query().Get("result"); resultID != "" {
		var err error
		data, err = s.formFromResult(r, resultID)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
	}
	data.Lookup.HasFragella = s.lookup.fragella != nil
	data.Lookup.Remaining = s.remainingSearches(r.Context())
	renderPage(w, r, pages.PerfumeForm(data), http.StatusOK)
}

func (s *Server) formFromResult(r *http.Request, resultID string) (pages.PerfumeFormData, error) {
	userID, _ := auth.UserIDFrom(r.Context())
	candidate, found := s.lookup.chosen(userID, resultID)
	if !found {
		return pages.PerfumeFormData{Lookup: pages.LookupData{Notice: noticeExpired}}, nil
	}

	var notices []string
	draft, err := s.lookup.details(r.Context(), candidate)
	if err != nil {
		draft = perfume.Draft{Name: candidate.Name, Brand: candidate.Brand}
		notice := noticeNoDetails
		if !errors.Is(err, source.ErrNoDetails) {
			slog.Warn("source details failed", "error", err)
			notice = noticeLoadError
		}
		notices = append(notices, notice)
	}

	owned, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		return pages.PerfumeFormData{}, err
	}
	if isOwned(owned, draft.Brand, draft.Name) {
		notices = append(notices, noticeOwned)
	}

	form := formFromDraft(draft, candidate)
	form.Lookup.Notice = strings.Join(notices, " ")
	return form, nil
}

func (s *Server) perfumeLookup(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	if err := parseForm(w, r); err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	query := strings.TrimSpace(r.PostFormValue("q"))
	wantScento := r.PostFormValue("source") == string(perfume.SourceScento)
	result := pages.LookupData{Query: query, HasFragella: s.lookup.fragella != nil}

	length := utf8.RuneCountInString(query)
	if length < minQueryLength || length > maxQueryLength {
		result.Notice = "Gib mindestens 3 Zeichen ein, höchstens 100."
		s.renderLookup(w, r, result)
		return
	}

	found, notice, err := s.lookup.find(r.Context(), userID, query, wantScento)
	result.Notice = notice
	if err != nil {
		slog.Warn("lookup failed", "error", err)
		result.Notice = strings.TrimSpace(notice + " " + found.origin.Label() + " ist gerade nicht erreichbar. Versuch es später noch einmal oder trag das Parfüm selbst ein.")
		s.renderLookup(w, r, result)
		return
	}

	owned, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	result.Searched = found.origin
	for position, candidate := range found.hits {
		result.Hits = append(result.Hits, pages.LookupHit{
			ResultID:  found.resultID(position),
			Candidate: candidate,
			Owned:     isOwned(owned, candidate.Brand, candidate.Name),
		})
	}
	s.renderLookup(w, r, result)
}

func (s *Server) renderLookup(w http.ResponseWriter, r *http.Request, result pages.LookupData) {
	result.Remaining = s.remainingSearches(r.Context())
	renderPage(w, r, pages.PerfumeForm(pages.PerfumeFormData{Lookup: result}), http.StatusOK)
}

// remainingSearches is nil without a key or when Fragella does not answer in time.
func (s *Server) remainingSearches(ctx context.Context) *int {
	if s.lookup.fragella == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, usageTimeout)
	defer cancel()

	remaining, err := s.lookup.fragella.Remaining(ctx)
	if err != nil {
		slog.Warn("fragella usage failed", "error", err)
		return nil
	}
	return &remaining
}

func isOwned(owned []perfume.Perfume, brand, name string) bool {
	return slices.ContainsFunc(owned, func(item perfume.Perfume) bool {
		return strings.EqualFold(item.Brand, brand) && strings.EqualFold(item.Name, name)
	})
}

func formFromDraft(draft perfume.Draft, candidate source.Candidate) pages.PerfumeFormData {
	form := formFromPerfume(perfume.Perfume{
		Name:            draft.Name,
		Brand:           draft.Brand,
		Concentration:   draft.Concentration,
		ReleaseYear:     draft.ReleaseYear,
		BottleKind:      perfume.BottleKindBottle,
		FillLevel:       perfume.FillLevelFull,
		ListedSillage:   draft.ListedSillage,
		ListedLongevity: draft.ListedLongevity,
		Notes:           draft.Notes,
	})
	form.Directions = draft.Directions
	if len(draft.Directions) > 0 {
		form.MainDirection = draft.Directions[0]
	}
	form.Seasons = draft.Seasons
	form.Daytimes = draft.Daytimes
	form.Occasions = draft.Occasions
	form.Source = candidate.Source
	form.SourceReference = candidate.Reference
	form.ImageURL = draft.ImageURL
	return form
}
