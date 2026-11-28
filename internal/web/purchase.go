package web

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"perfumelog/internal/auth"
	"perfumelog/internal/perfume"
	"perfumelog/internal/purchase"
	"perfumelog/internal/source"
	"perfumelog/ui/pages"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	purchaseNoticeNoDetails = "Die Quelle liefert keine Duftdetails. Nur dein gewählter Anlass kann noch geprüft werden."
	purchaseNoticeLoadError = "Die Duftdetails ließen sich nicht laden. Nur dein gewählter Anlass kann noch geprüft werden."
)

func (s *Server) purchasePage(w http.ResponseWriter, r *http.Request) {
	s.renderPurchaseSearch(w, r, pages.PurchaseSearchData{})
}

func (s *Server) purchaseLookup(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	if err := parseForm(w, r); err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	query := strings.TrimSpace(r.PostFormValue("q"))
	occasion, _ := perfume.ParseValue(r.PostFormValue("occasion"), perfume.Occasions())
	data := pages.PurchaseSearchData{Lookup: pages.PurchaseLookupData{Query: query, Occasion: occasion}}
	length := utf8.RuneCountInString(query)
	if length < minQueryLength || length > maxQueryLength {
		data.Lookup.Notice = "Gib mindestens 3 Zeichen ein, höchstens 100."
		s.renderPurchaseSearch(w, r, data)
		return
	}

	origin := perfume.SourceScento
	if r.PostFormValue("source") == string(perfume.SourceFragella) {
		origin = perfume.SourceFragella
	}
	data.Searched = origin
	found, err := s.lookup.findPurchase(r.Context(), userID, query, origin)
	if err != nil {
		slog.Warn("purchase lookup failed", "source", origin, "error", err)
		data.Lookup.Notice = purchaseSourceError(origin, err)
		s.renderPurchaseSearch(w, r, data)
		return
	}

	parameters := url.Values{"search": {strconv.Itoa(found.id)}, "q": {query}}
	if occasion != "" {
		parameters.Set("occasion", string(occasion))
	}
	http.Redirect(w, r, "/purchase/search?"+parameters.Encode(), http.StatusSeeOther)
}

func (s *Server) purchaseResults(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	parameters := r.URL.Query()
	occasion, _ := perfume.ParseValue(parameters.Get("occasion"), perfume.Occasions())
	data := pages.PurchaseSearchData{Lookup: pages.PurchaseLookupData{Query: parameters.Get("q"), Occasion: occasion}}
	if !parameters.Has("search") {
		s.renderPurchaseSearch(w, r, data)
		return
	}

	searchID, _ := strconv.Atoi(parameters.Get("search"))
	found, ok := s.lookup.kept(userID, searchID, data.Lookup.Query)
	if !ok {
		data.Lookup.Notice = noticeExpired
		s.renderPurchaseSearch(w, r, data)
		return
	}
	s.renderPurchaseSearch(w, r, purchaseSearchData(found, data.Lookup))
}

func purchaseSearchData(found search, lookupData pages.PurchaseLookupData) pages.PurchaseSearchData {
	data := pages.PurchaseSearchData{Lookup: lookupData, Searched: found.origin, Rest: found.rest}
	for position, candidate := range found.hits {
		data.Hits = append(data.Hits, pages.PurchaseHit{
			ResultID:  found.resultID(position),
			Candidate: candidate,
			Exact:     purchase.ExactMatch(lookupData.Query, candidate.Name, candidate.Brand),
		})
	}
	return data
}

func (s *Server) renderPurchaseSearch(w http.ResponseWriter, r *http.Request, data pages.PurchaseSearchData) {
	userID, _ := auth.UserIDFrom(r.Context())
	data.Lookup.HasFragella = s.lookup.fragellaFor(userID) != nil
	data.Lookup.ShowFragella = data.Lookup.HasFragella && data.Searched == perfume.SourceScento && !hasUsableExactHit(data.Hits)
	if data.Lookup.ShowFragella || data.Searched == perfume.SourceFragella {
		data.Lookup.Remaining = s.remainingSearches(r.Context(), userID)
	}
	renderPage(w, r, pages.PurchaseSearch(data), http.StatusOK)
}

func hasUsableExactHit(hits []pages.PurchaseHit) bool {
	for _, hit := range hits {
		if hit.Exact && hit.Candidate.HasDetails() {
			return true
		}
	}
	return false
}

func purchaseSourceError(origin perfume.Source, err error) string {
	if origin == perfume.SourceFragella && errors.Is(err, source.ErrQuota) {
		return "Das Fragella-Kontingent ist leer. Bei Scento kannst du weiterhin kostenlos suchen."
	}
	return origin.Label() + " ist gerade nicht erreichbar. Versuch es später noch einmal."
}

func (s *Server) purchaseCheck(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	candidate, found := s.lookup.chosen(userID, r.URL.Query().Get("result"))
	if !found {
		data := pages.PurchaseSearchData{Lookup: pages.PurchaseLookupData{Notice: noticeExpired}}
		s.renderPurchaseSearch(w, r, data)
		return
	}
	occasion, _ := perfume.ParseValue(r.URL.Query().Get("occasion"), perfume.Occasions())
	draft, notice := s.purchaseDraft(r, userID, candidate)
	owned, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	data := pages.PurchaseResultData{
		Candidate:  draft,
		Searched:   candidate.Source,
		Occasion:   occasion,
		Assessment: purchase.Check(owned, draft, occasion),
		Notice:     notice,
	}
	renderPage(w, r, pages.PurchaseResult(data), http.StatusOK)
}

func (s *Server) purchaseDraft(r *http.Request, userID int64, candidate source.Candidate) (perfume.Draft, string) {
	draft, err := s.lookup.details(r.Context(), userID, candidate)
	if err == nil {
		if draft.Name == "" {
			draft.Name = candidate.Name
		}
		if draft.Brand == "" {
			draft.Brand = candidate.Brand
		}
		return draft, ""
	}

	if !errors.Is(err, source.ErrNoDetails) {
		slog.Warn("purchase details failed", "error", err)
	}
	draft = perfume.Draft{Name: candidate.Name, Brand: candidate.Brand}
	if errors.Is(err, source.ErrNoDetails) {
		return draft, purchaseNoticeNoDetails
	}
	return draft, purchaseNoticeLoadError
}
