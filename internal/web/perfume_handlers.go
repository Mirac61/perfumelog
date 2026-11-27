package web

import (
	"errors"
	"log/slog"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/perfume"
	"perfumelog/internal/store"
	"perfumelog/ui/pages"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

func (s *Server) perfumeCreate(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	form, err := parsePerfumeForm(w, r)
	if err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}
	p, err := toPerfume(form)
	if err != nil {
		if errors.Is(err, errInvalidForm) {
			http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
			return
		}
		s.renderForm(w, r, withError(form, err.Error()))
		return
	}

	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	if p.Source != perfume.SourceManual {
		p.SourceFetchedAt = now
	}

	id, err := s.perfumes.Create(r.Context(), userID, p)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if p.Source == perfume.SourceFragella && form.ImageURL != "" && s.lookup.fragella != nil {
		// The perfume is saved even without its picture.
		if err := s.saveTitleImage(r.Context(), userID, id, form.ImageURL); err != nil {
			slog.Warn("title image not saved", "error", err)
		}
	}
	http.Redirect(w, r, perfumePath(id)+"?saved=1", http.StatusSeeOther) //nolint:gosec // Pfad aus fester Vorsilbe und Zahl
}

func (s *Server) perfumeDetail(w http.ResponseWriter, r *http.Request) {
	item, found := s.loadPerfume(w, r)
	if !found {
		return
	}
	data := pages.PerfumeDetailData{Perfume: item, JustSaved: r.URL.Query().Get("saved") == "1"}
	s.renderDetail(w, r, data, http.StatusOK)
}

func (s *Server) perfumeEdit(w http.ResponseWriter, r *http.Request) {
	item, found := s.loadPerfume(w, r)
	if !found {
		return
	}
	s.renderForm(w, r, formFromPerfume(item))
}

// loadPerfume reads the perfume named in the path. When it reports false, the response is already written.
func (s *Server) loadPerfume(w http.ResponseWriter, r *http.Request) (perfume.Perfume, bool) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := perfumeID(r)
	if err != nil {
		notFound(w, r)
		return perfume.Perfume{}, false
	}

	item, err := s.perfumes.Get(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		notFound(w, r)
		return perfume.Perfume{}, false
	}
	if err != nil {
		s.internalError(w, r, err)
		return perfume.Perfume{}, false
	}
	return item, true
}

func (s *Server) perfumeUpdate(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	existing, found := s.loadPerfume(w, r)
	if !found {
		return
	}

	form, err := parsePerfumeForm(w, r)
	if err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}
	form.ID = existing.ID
	form.HasRemainingML = existing.RemainingML != nil

	p, err := toUpdatedPerfume(form, existing)
	if err != nil {
		if errors.Is(err, errInvalidForm) {
			http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
			return
		}
		s.renderForm(w, r, withError(form, err.Error()))
		return
	}

	p.ID = existing.ID
	p.UpdatedAt = time.Now().UTC()
	if err := s.perfumes.Update(r.Context(), userID, p); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			notFound(w, r)
			return
		}
		s.internalError(w, r, err)
		return
	}
	http.Redirect(w, r, perfumePath(existing.ID), http.StatusSeeOther) //nolint:gosec // Pfad aus fester Vorsilbe und Zahl
}

func (s *Server) perfumeScales(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := perfumeID(r)
	if err != nil {
		notFound(w, r)
		return
	}
	scales, valid := parseScalesForm(w, r)
	if !valid {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	err = s.perfumes.SetScales(r.Context(), userID, id, scales, time.Now().UTC())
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

func (s *Server) perfumeDelete(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := perfumeID(r)
	if err != nil {
		notFound(w, r)
		return
	}

	deleted, err := s.perfumes.Get(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if err := s.perfumes.Delete(r.Context(), userID, id); err != nil {
		s.internalError(w, r, err)
		return
	}
	// Files go last: a failed delete must not leave a perfume without its photos.
	for _, photo := range deleted.Photos {
		if err := s.photos.Remove(photo.FileName); err != nil {
			slog.Error("remove photo file", "error", err)
		}
	}
	http.Redirect(w, r, "/collection", http.StatusSeeOther)
}

// renderForm adds the own collection, which feeds the suggestions for the original of a dupe.
func (s *Server) renderForm(w http.ResponseWriter, r *http.Request, data pages.PerfumeFormData) {
	userID, _ := auth.UserIDFrom(r.Context())
	owned, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	data.Owned = owned
	renderPage(w, r, pages.PerfumeForm(data), http.StatusOK)
}

// renderDetail looks up dupes in the own collection only, so nothing foreign is ever linked.
func (s *Server) renderDetail(w http.ResponseWriter, r *http.Request, data pages.PerfumeDetailData, status int) {
	userID, _ := auth.UserIDFrom(r.Context())
	owned, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	original, hasOriginal := perfume.OriginalOf(data.Perfume, owned)
	data.Dupes = pages.DupeLinks{Original: original, HasOriginal: hasOriginal, Dupes: perfume.DupesOf(data.Perfume, owned)}
	renderPage(w, r, pages.PerfumeDetail(data), status)
}

func perfumePath(id int64) string {
	return "/perfumes/" + strconv.FormatInt(id, 10)
}

func perfumeID(r *http.Request) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
}

func withError(form pages.PerfumeFormData, message string) pages.PerfumeFormData {
	form.Error = message
	return form
}
