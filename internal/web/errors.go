package web

import (
	"log/slog"
	"net/http"
	"perfumelog/ui/pages"
	"time"

	"github.com/go-chi/httprate"
)

func notFound(w http.ResponseWriter, r *http.Request) {
	page := pages.ErrorPage("Das gibt es nicht", "Die Adresse stimmt nicht oder der Eintrag wurde gelöscht.")
	renderPage(w, r, page, http.StatusNotFound)
}

func tooManyRequests(w http.ResponseWriter, r *http.Request) {
	page := pages.ErrorPage("Zu viele Anfragen", "Warte kurz und versuch es dann noch einmal.")
	renderPage(w, r, page, http.StatusTooManyRequests)
}

// internalError logs the cause. The page tells nothing about it.
func (s *Server) internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("Interner Fehler", "error", err)
	page := pages.ErrorPage("Das hat nicht geklappt", "Auf dem Server ist ein Fehler passiert. Versuch es noch einmal.")
	renderPage(w, r, page, http.StatusInternalServerError)
}

// limit wraps httprate, so every limit answers with the same page.
func limit(requests int, window time.Duration, key httprate.KeyFunc) func(http.Handler) http.Handler {
	return httprate.LimitBy(requests, window, key, httprate.WithLimitHandler(tooManyRequests))
}
