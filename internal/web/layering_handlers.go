package web

import (
	"errors"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/layering"
	"perfumelog/internal/perfume"
	"perfumelog/internal/store"
	"perfumelog/ui/pages"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func (s *Server) layeringPage(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	all, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	combos, err := s.combos.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	data := s.prepareLayeringData(r, userID, all, combos)
	renderPage(w, r, pages.Layering(data), http.StatusOK)
}

func (s *Server) prepareLayeringData(r *http.Request, userID int64, all []perfume.Perfume, combos []perfume.Combo) pages.LayeringData {
	firstID, _ := strconv.ParseInt(r.URL.Query().Get("first"), 10, 64)
	secondID, _ := strconv.ParseInt(r.URL.Query().Get("second"), 10, 64)

	firstPerfume, secondPerfume := matchSelectedPair(all, firstID, secondID)
	data := pages.LayeringData{
		AvailablePerfumes: all,
		Combos:            combos,
	}
	if firstPerfume != nil {
		data.FirstID = firstPerfume.ID
		data.FirstPerfume = firstPerfume
	}
	if secondPerfume != nil {
		data.SecondID = secondPerfume.ID
		data.SecondPerfume = secondPerfume
	}

	if data.FirstPerfume != nil && data.SecondPerfume == nil {
		savedPairs := makeSavedPairsMap(combos)
		data.Candidates = layering.SuggestPartners(*data.FirstPerfume, all, savedPairs)
	} else if data.FirstPerfume != nil && data.SecondPerfume != nil {
		var saved *perfume.Combo
		if existing, err := s.combos.GetByPair(r.Context(), userID, data.FirstID, data.SecondID); err == nil {
			saved = &existing
		}
		analysis := layering.AnalyzePair(*data.FirstPerfume, *data.SecondPerfume, saved)
		data.Analysis = &analysis
	}
	return data
}

func matchSelectedPair(all []perfume.Perfume, firstID, secondID int64) (*perfume.Perfume, *perfume.Perfume) {
	var first, second *perfume.Perfume
	for i := range all {
		if all[i].ID == firstID {
			first = &all[i]
		}
		if all[i].ID == secondID && secondID != firstID {
			second = &all[i]
		}
	}
	return first, second
}

func makeSavedPairsMap(combos []perfume.Combo) map[[2]int64]bool {
	savedPairs := make(map[[2]int64]bool, len(combos))
	for _, combo := range combos {
		savedPairs[layering.PairKey(combo.FirstPerfumeID, combo.SecondPerfumeID)] = true
	}
	return savedPairs
}

func (s *Server) comboNew(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	all, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	firstID, _ := strconv.ParseInt(r.URL.Query().Get("first"), 10, 64)
	secondID, _ := strconv.ParseInt(r.URL.Query().Get("second"), 10, 64)

	renderPage(w, r, pages.ComboForm(pages.ComboFormData{
		FirstPerfumeID:    firstID,
		SecondPerfumeID:   secondID,
		AvailablePerfumes: all,
	}), http.StatusOK)
}

func (s *Server) comboCreate(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	formData, err := parseComboForm(r)
	if err != nil {
		s.renderComboFormError(w, r, formData, "Ungültige Eingabe.")
		return
	}

	combo := toPerfumeCombo(formData)
	combo.UserID = userID

	if err := combo.Validate(); err != nil {
		s.renderComboFormError(w, r, formData, err.Error())
		return
	}

	_, err = s.combos.Create(r.Context(), userID, combo)
	if errors.Is(err, store.ErrComboDuplicate) {
		formData.DuplicateComboID = s.existingComboID(r, userID, formData.FirstPerfumeID, formData.SecondPerfumeID)
		s.renderComboFormError(w, r, formData, "Diese Kombination hast du bereits gespeichert.")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		s.renderComboFormError(w, r, formData, "Ein ausgewähltes Parfüm wurde nicht gefunden.")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	http.Redirect(w, r, "/layering", http.StatusSeeOther)
}

func (s *Server) comboEdit(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		notFound(w, r)
		return
	}

	combo, err := s.combos.Get(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	all, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	formData := pages.ComboFormData{
		ID:                combo.ID,
		FirstPerfumeID:    combo.FirstPerfumeID,
		SecondPerfumeID:   combo.SecondPerfumeID,
		Rating:            combo.Rating,
		Note:              combo.Note,
		Occasions:         combo.Occasions(),
		Seasons:           combo.Seasons(),
		AvailablePerfumes: all,
	}

	renderPage(w, r, pages.ComboForm(formData), http.StatusOK)
}

func (s *Server) comboUpdate(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		notFound(w, r)
		return
	}

	formData, err := parseComboForm(r)
	if err != nil {
		formData.ID = id
		s.renderComboFormError(w, r, formData, "Ungültige Eingabe.")
		return
	}
	formData.ID = id

	combo := toPerfumeCombo(formData)
	combo.ID = id
	combo.UserID = userID

	if err := combo.Validate(); err != nil {
		s.renderComboFormError(w, r, formData, err.Error())
		return
	}

	err = s.combos.Update(r.Context(), userID, combo)
	if errors.Is(err, store.ErrComboDuplicate) {
		formData.DuplicateComboID = s.existingComboID(r, userID, formData.FirstPerfumeID, formData.SecondPerfumeID)
		s.renderComboFormError(w, r, formData, "Diese Kombination gibt es schon.")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	http.Redirect(w, r, "/layering", http.StatusSeeOther)
}

func (s *Server) comboDelete(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		notFound(w, r)
		return
	}

	if err := s.combos.Delete(r.Context(), userID, id); err != nil && !errors.Is(err, store.ErrNotFound) {
		s.internalError(w, r, err)
		return
	}

	http.Redirect(w, r, "/layering", http.StatusSeeOther)
}

func (s *Server) existingComboID(r *http.Request, userID, firstPerfumeID, secondPerfumeID int64) int64 {
	existing, err := s.combos.GetByPair(r.Context(), userID, firstPerfumeID, secondPerfumeID)
	if err != nil {
		return 0
	}
	return existing.ID
}

func (s *Server) renderComboFormError(w http.ResponseWriter, r *http.Request, formData pages.ComboFormData, errMsg string) {
	userID, _ := auth.UserIDFrom(r.Context())
	all, _ := s.perfumes.List(r.Context(), userID)
	formData.AvailablePerfumes = all
	formData.Error = errMsg
	renderPage(w, r, pages.ComboForm(formData), http.StatusUnprocessableEntity)
}

func parseComboForm(r *http.Request) (pages.ComboFormData, error) {
	if err := r.ParseForm(); err != nil {
		return pages.ComboFormData{}, err
	}

	firstID, _ := strconv.ParseInt(r.FormValue("first_perfume_id"), 10, 64)
	secondID, _ := strconv.ParseInt(r.FormValue("second_perfume_id"), 10, 64)

	var rating *int
	if rawRating := strings.TrimSpace(r.FormValue("rating")); rawRating != "" && rawRating != "0" {
		if val, err := strconv.Atoi(rawRating); err == nil && val >= 1 && val <= 5 {
			rating = &val
		}
	}

	var occasions []perfume.Occasion
	for _, raw := range r.Form["occasions"] {
		if occ, ok := perfume.ParseValue(raw, perfume.Occasions()); ok {
			occasions = append(occasions, occ)
		}
	}

	var seasons []perfume.Season
	for _, raw := range r.Form["seasons"] {
		if s, ok := perfume.ParseValue(raw, perfume.Seasons()); ok {
			seasons = append(seasons, s)
		}
	}

	return pages.ComboFormData{
		FirstPerfumeID:  firstID,
		SecondPerfumeID: secondID,
		Rating:          rating,
		Note:            strings.TrimSpace(r.FormValue("note")),
		Occasions:       occasions,
		Seasons:         seasons,
	}, nil
}

func toPerfumeCombo(data pages.ComboFormData) perfume.Combo {
	var tags []perfume.Tag
	for _, o := range data.Occasions {
		tags = append(tags, perfume.Tag{Kind: perfume.TagKindOccasion, Value: string(o)})
	}
	for _, s := range data.Seasons {
		tags = append(tags, perfume.Tag{Kind: perfume.TagKindSeason, Value: string(s)})
	}

	return perfume.Combo{
		ID:              data.ID,
		FirstPerfumeID:  data.FirstPerfumeID,
		SecondPerfumeID: data.SecondPerfumeID,
		Rating:          data.Rating,
		Note:            data.Note,
		Tags:            tags,
	}
}
