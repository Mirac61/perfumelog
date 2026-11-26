package web

import (
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/ui/pages"
)

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFrom(r.Context())
	perfumes, err := s.perfumes.List(r.Context(), userID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	renderPage(w, r, pages.Home(perfumes), http.StatusOK)
}
