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
	"strconv"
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
	userID, _ := auth.UserIDFrom(r.Context())
	data.Lookup.HasFragella = s.lookup.fragellaFor(userID) != nil
	data.Lookup.Remaining = s.remainingSearches(r.Context(), userID)
	s.renderForm(w, r, data)
}

func (s *Server) formFromResult(r *http.Request, resultID string) (pages.PerfumeFormData, error) {
	userID, _ := auth.UserIDFrom(r.Context())
	candidate, found := s.lookup.chosen(userID, resultID)
	if !found {
		return pages.PerfumeFormData{Lookup: pages.LookupData{Notice: noticeExpired}}, nil
	}

	var notices []string
	draft, err := s.lookup.details(r.Context(), userID, candidate)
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
	data := pages.SearchData{Lookup: pages.LookupData{Query: query}}

	length := utf8.RuneCountInString(query)
	if length < minQueryLength || length > maxQueryLength {
		data.Lookup.Notice = "Gib mindestens 3 Zeichen ein, höchstens 100."
		s.renderLookup(w, r, data)
		return
	}

	found, fallback, err := s.lookup.find(r.Context(), userID, query, wantScento)
	if err != nil {
		slog.Warn("lookup failed", "error", err)
		outage := found.origin.Label() + " ist gerade nicht erreichbar. Versuch es später noch einmal oder trag das Parfüm selbst ein."
		data.Lookup.Notice = strings.TrimSpace(fallbackNotice(fallback) + " " + outage)
		s.renderLookup(w, r, data)
		return
	}

	data.SearchID = found.id
	data.Fallback = fallback
	http.Redirect(w, r, data.Href(), http.StatusSeeOther)
}

func (s *Server) lookupResults(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	parameters := r.URL.Query()
	data := pages.SearchData{Lookup: pages.LookupData{Query: parameters.Get("q")}}
	if !parameters.Has("search") {
		s.renderLookup(w, r, data)
		return
	}

	// A broken number becomes 0, which no search has.
	searchID, _ := strconv.Atoi(parameters.Get("search"))
	found, ok := s.lookup.kept(userID, searchID, data.Lookup.Query)
	if !ok {
		data.Lookup.Notice = noticeExpired
		s.renderLookup(w, r, data)
		return
	}

	owned, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	s.renderLookup(w, r, searchData(found, parameters, owned))
}

func (s *Server) renderLookup(w http.ResponseWriter, r *http.Request, data pages.SearchData) {
	userID, _ := auth.UserIDFrom(r.Context())
	data.Lookup.HasFragella = s.lookup.fragellaFor(userID) != nil
	data.Lookup.Remaining = s.remainingSearches(r.Context(), userID)
	renderPage(w, r, pages.Search(data), http.StatusOK)
}

// remainingSearches is nil without a key or when Fragella does not answer in time.
func (s *Server) remainingSearches(ctx context.Context, userID int64) *int {
	client := s.lookup.fragellaFor(userID)
	if client == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, usageTimeout)
	defer cancel()

	remaining, err := client.Remaining(ctx)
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
