package web

import (
	"net/http"
	"perfumelog/ui/assets"
	"perfumelog/ui/pages"
)

func (s *Server) credits(w http.ResponseWriter, r *http.Request) {
	credits, err := assets.NoteCredits()
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	renderPage(w, r, pages.Credits(credits), http.StatusOK)
}
