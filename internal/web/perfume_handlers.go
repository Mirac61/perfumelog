package web

import (
	"errors"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/store"
	"perfumelog/ui/pages"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

func (s *Server) perfumeForm(w http.ResponseWriter, r *http.Request) {
	renderPage(w, r, pages.PerfumeForm(pages.PerfumeFormData{}), http.StatusOK)
}

func (s *Server) perfumeCreate(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	form, err := parsePerfumeForm(r)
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
		renderPage(w, r, pages.PerfumeForm(withError(form, err.Error())), http.StatusOK)
		return
	}

	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now

	id, err := s.perfumes.Create(r.Context(), userID, p)
	if err != nil {
		s.internalError(w, err)
		return
	}
	http.Redirect(w, r, "/perfumes/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *Server) perfumeDetail(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := perfumeID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	p, err := s.perfumes.Get(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	renderPage(w, r, pages.PerfumeDetail(p), http.StatusOK)
}

func (s *Server) perfumeEdit(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := perfumeID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	p, err := s.perfumes.Get(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	renderPage(w, r, pages.PerfumeForm(formFromPerfume(p)), http.StatusOK)
}

func (s *Server) perfumeUpdate(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := perfumeID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	form, err := parsePerfumeForm(r)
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
		form.ID = id
		renderPage(w, r, pages.PerfumeForm(withError(form, err.Error())), http.StatusOK)
		return
	}

	p.ID = id
	p.UpdatedAt = time.Now().UTC()
	if err := s.perfumes.Update(r.Context(), userID, p); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		s.internalError(w, err)
		return
	}
	http.Redirect(w, r, "/perfumes/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *Server) perfumeDelete(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := perfumeID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Vor dem Löschen die Fotodateien entfernen.
	p, err := s.perfumes.Get(r.Context(), userID, id)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.internalError(w, err)
		return
	}
	for _, photo := range p.Photos {
		_ = s.photos.Remove(photo.FileName)
	}

	if err := s.perfumes.Delete(r.Context(), userID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		s.internalError(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func perfumeID(r *http.Request) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
}

func withError(form pages.PerfumeFormData, message string) pages.PerfumeFormData {
	form.Error = message
	return form
}
