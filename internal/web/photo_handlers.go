package web

import (
	"errors"
	"io"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/perfume"
	"perfumelog/internal/photo"
	"perfumelog/internal/store"
	"perfumelog/ui/pages"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// maxPhotoBytes begrenzt Foto-Uploads (docs/architektur.md, Abschnitt 6).
const maxPhotoBytes = 5 << 20

const (
	uploadTooBig     = "Das Foto ist größer als 5 MB. Nimm ein kleineres."
	uploadMissing    = "Wähl zuerst ein Foto aus."
	uploadUnreadable = "Das Foto konnte nicht gelesen werden. Versuch es noch einmal."
)

func (s *Server) photoUpload(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	owned, found := s.loadPerfume(w, r)
	if !found {
		return
	}

	data, problem := readUpload(w, r)
	if problem != "" {
		s.rejectUpload(w, r, owned, problem)
		return
	}

	fileName, err := s.photos.Save(data)
	switch {
	case errors.Is(err, photo.ErrNotJPEG):
		s.rejectUpload(w, r, owned, photo.ErrNotJPEG.Error()+".")
		return
	case errors.Is(err, photo.ErrTooLarge):
		s.rejectUpload(w, r, owned, photo.ErrTooLarge.Error()+".")
		return
	case err != nil:
		s.internalError(w, r, err)
		return
	}

	if _, err := s.perfumes.AddPhoto(r.Context(), userID, owned.ID, perfume.Photo{
		FileName:  fileName,
		Origin:    perfume.PhotoOriginOwn,
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		_ = s.photos.Remove(fileName)
		s.internalError(w, r, err)
		return
	}

	http.Redirect(w, r, perfumePath(owned.ID), http.StatusSeeOther)
}

// readUpload returns either the photo or the message that tells the user why there is none.
func readUpload(w http.ResponseWriter, r *http.Request) (data []byte, problem string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoBytes)
	if err := r.ParseMultipartForm(maxPhotoBytes); err != nil { //nolint:gosec // MaxBytesReader begrenzt den Body auf 5 MB
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return nil, uploadTooBig
		}
		return nil, uploadUnreadable
	}

	file, _, err := r.FormFile("photo")
	if err != nil {
		return nil, uploadMissing
	}
	defer func() { _ = file.Close() }()

	data, err = io.ReadAll(file)
	if err != nil {
		return nil, uploadUnreadable
	}
	return data, ""
}

func (s *Server) rejectUpload(w http.ResponseWriter, r *http.Request, item perfume.Perfume, problem string) {
	data := pages.PerfumeDetailData{Perfume: item, PhotoError: problem}
	s.renderDetail(w, r, data, http.StatusUnprocessableEntity)
}

func (s *Server) photoServe(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		notFound(w, r)
		return
	}

	record, err := s.perfumes.Photo(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	path := s.photos.Path(record.FileName)
	if r.URL.Query().Get("size") == "thumb" {
		path = s.photos.ThumbPath(record.FileName)
	}
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	http.ServeFile(w, r, path)
}

func (s *Server) photoCover(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		notFound(w, r)
		return
	}

	record, err := s.perfumes.SetCoverPhoto(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	http.Redirect(w, r, perfumePath(record.PerfumeID), http.StatusSeeOther) //nolint:gosec // Pfad aus fester Vorsilbe und Zahl
}

func (s *Server) photoDelete(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		notFound(w, r)
		return
	}

	record, err := s.perfumes.DeletePhoto(r.Context(), userID, id)
	if errors.Is(err, store.ErrNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	_ = s.photos.Remove(record.FileName)

	http.Redirect(w, r, perfumePath(record.PerfumeID), http.StatusSeeOther)
}
