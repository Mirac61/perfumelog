package web

import (
	"bytes"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"
)

// renderPage rendert eine Seite in einen Puffer, damit ein Render-Fehler noch
// als sauberes 500 beantwortet werden kann.
func renderPage(w http.ResponseWriter, r *http.Request, component templ.Component, status int) {
	var buf bytes.Buffer
	if err := component.Render(r.Context(), &buf); err != nil {
		slog.Error("Seite rendern fehlgeschlagen", "error", err)
		http.Error(w, "Interner Fehler", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		slog.Error("Antwort schreiben fehlgeschlagen", "error", err)
	}
}

func (s *Server) internalError(w http.ResponseWriter, err error) {
	slog.Error("Interner Fehler", "error", err)
	http.Error(w, "Interner Fehler", http.StatusInternalServerError)
}
