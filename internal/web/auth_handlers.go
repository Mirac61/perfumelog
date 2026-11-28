package web

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/ui/pages"
	"strconv"
	"time"
)

// maxFormBytes begrenzt normale Formulare (docs/architektur.md, Abschnitt 6).
const maxFormBytes = 64 << 10

func parseForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	return r.ParseForm()
}

func (s *Server) loginForm(w http.ResponseWriter, r *http.Request) {
	if s.config.DevNoLogin {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	hasUsers, err := s.auth.HasUsers(r.Context())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if !hasUsers {
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}
	if s.isLoggedIn(r) {
		http.Redirect(w, r, auth.SafeNext(r.URL.Query().Get("next")), http.StatusSeeOther) //nolint:gosec // SafeNext begrenzt auf eigene Pfade
		return
	}

	renderPage(w, r, pages.Login(pages.LoginData{Next: r.URL.Query().Get("next")}), http.StatusOK)
}

func (s *Server) loginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		http.Error(w, "Formular konnte nicht gelesen werden", http.StatusBadRequest)
		return
	}

	email := r.PostFormValue("email")
	next := auth.SafeNext(r.PostFormValue("next"))

	keys := loginKeys(r, email)
	if remaining := s.lockout.locked(keys...); remaining > 0 {
		slog.Warn("login blocked", "email", email, "remaining", remaining.Round(time.Second))
		w.Header().Set("Retry-After", strconv.Itoa(int(remaining.Seconds())+1))
		renderPage(w, r, pages.Login(pages.LoginData{
			Email: email,
			Next:  next,
			Error: lockoutMessage(remaining),
		}), http.StatusTooManyRequests)
		return
	}

	token, err := s.auth.Login(r.Context(), email, r.PostFormValue("password"))
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			s.lockout.fail(keys...)
			slog.Warn("login failed", "email", email)
			renderPage(w, r, pages.Login(pages.LoginData{
				Email: email,
				Next:  next,
				Error: auth.ErrInvalidCredentials.Error(),
			}), http.StatusUnauthorized)
			return
		}
		s.internalError(w, r, err)
		return
	}

	s.lockout.reset(keys...)
	auth.SetSessionCookie(w, token, s.config.CookieSecure)
	http.Redirect(w, r, next, http.StatusSeeOther) //nolint:gosec // next ist über SafeNext auf eigene Pfade begrenzt
}

func (s *Server) registerForm(w http.ResponseWriter, r *http.Request) {
	if s.config.DevNoLogin {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	hasUsers, err := s.auth.HasUsers(r.Context())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if hasUsers {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	renderPage(w, r, pages.Register(pages.RegisterData{}), http.StatusOK)
}

func (s *Server) registerSubmit(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		http.Error(w, "Formular konnte nicht gelesen werden", http.StatusBadRequest)
		return
	}

	email := r.PostFormValue("email")
	password := r.PostFormValue("password")

	if !tokenMatches(r.PostFormValue("setup_token"), s.config.SetupToken) {
		renderPage(w, r, pages.Register(pages.RegisterData{
			Email: email,
			Error: "Der Setup-Token stimmt nicht.",
		}), http.StatusUnprocessableEntity)
		return
	}

	if _, err := s.auth.Register(r.Context(), email, password); err != nil {
		switch {
		case errors.Is(err, auth.ErrRegistrationClosed):
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		case errors.Is(err, auth.ErrPasswordLength):
			renderPage(w, r, pages.Register(pages.RegisterData{
				Email: email,
				Error: auth.ErrPasswordLength.Error(),
			}), http.StatusUnprocessableEntity)
		default:
			s.internalError(w, r, err)
		}
		return
	}

	// Konto angelegt: direkt anmelden, damit man nicht gleich nochmal muss.
	token, err := s.auth.Login(r.Context(), email, password)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	auth.SetSessionCookie(w, token, s.config.CookieSecure)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if token, ok := auth.TokenFromRequest(r); ok {
		if err := s.auth.Logout(r.Context(), token); err != nil {
			s.internalError(w, r, err)
			return
		}
	}
	auth.ClearSessionCookie(w, s.config.CookieSecure)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// isLoggedIn prüft, ob zum Request eine gültige Sitzung gehört.
func (s *Server) isLoggedIn(r *http.Request) bool {
	token, ok := auth.TokenFromRequest(r)
	if !ok {
		return false
	}
	_, err := s.auth.Validate(r.Context(), token)
	return err == nil
}

// tokenMatches vergleicht zwei Tokens ohne Zeit-Seitenkanal über die Länge.
func tokenMatches(submitted, configured string) bool {
	submittedHash := sha256.Sum256([]byte(submitted))
	configuredHash := sha256.Sum256([]byte(configured))
	return subtle.ConstantTimeCompare(submittedHash[:], configuredHash[:]) == 1
}
