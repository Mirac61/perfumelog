package web

import (
	"errors"
	"io"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/perfume"
	"perfumelog/internal/photo"
	"perfumelog/internal/store"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// maxPhotoBytes begrenzt Foto-Uploads (docs/architektur.md, Abschnitt 6).
const maxPhotoBytes = 5 << 20

func (s *Server) photoUpload(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := perfumeID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if _, err := s.perfumes.Get(r.Context(), userID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		s.internalError(w, err)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoBytes)
	if err := r.ParseMultipartForm(maxPhotoBytes); err != nil { //nolint:gosec // MaxBytesReader begrenzt den Body auf 5 MB
		http.Error(w, "Foto zu groß oder ungültig.", http.StatusBadRequest)
		return
	}
	file, _, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, "Kein Foto gefunden.", http.StatusBadRequest)
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Foto konnte nicht gelesen werden.", http.StatusBadRequest)
		return
	}

	fileName, err := s.photos.Save(data)
	if err != nil {
		switch {
		case errors.Is(err, photo.ErrNotJPEG), errors.Is(err, photo.ErrTooLarge):
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		default:
			s.internalError(w, err)
		}
		return
	}

	if _, err := s.perfumes.AddPhoto(r.Context(), userID, id, perfume.Photo{
		FileName:  fileName,
		Origin:    perfume.PhotoOriginOwn,
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		_ = s.photos.Remove(fileName)
		s.internalError(w, err)
		return
	}

	http.Redirect(w, r, "/perfumes/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *Server) photoServe(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	record, err := s.perfumes.Photo(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}

	path := s.photos.Path(record.FileName)
	if r.URL.Query().Get("size") == "thumb" {
		path = s.photos.ThumbPath(record.FileName)
	}
	http.ServeFile(w, r, path)
}

func (s *Server) photoDelete(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	record, err := s.perfumes.DeletePhoto(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	_ = s.photos.Remove(record.FileName)

	http.Redirect(w, r, "/perfumes/"+strconv.FormatInt(record.PerfumeID, 10), http.StatusSeeOther)
}
