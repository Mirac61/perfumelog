package auth

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
)

// Eigener Name: Ein Secure-Cookie "session" einer HTTPS-App auf demselben Host lässt sich über HTTP nicht überschreiben.
const sessionCookie = "perfumelog_session"

// extendInterval: Sitzungen höchstens alle 15 Minuten verlängern.
const extendInterval = 15 * time.Minute

type contextKey int

const userIDKey contextKey = iota

// UserIDFrom liest die Benutzer-ID aus dem Request-Kontext.
func UserIDFrom(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey).(int64)
	return id, ok
}

// RequireAuth verlangt eine gültige Sitzung und verlängert sie gleitend.
// Browser landen per Redirect auf /login, htmx-Requests bekommen HX-Redirect.
func RequireAuth(service *Service, cookieSecure bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(sessionCookie)
			if err != nil || cookie.Value == "" {
				redirectToLogin(w, r)
				return
			}

			session, err := service.Validate(r.Context(), cookie.Value)
			if err != nil {
				redirectToLogin(w, r)
				return
			}

			now := time.Now().UTC()
			lastTouched := session.ExpiresAt.Add(-SessionTTL)
			if lastTouched.Before(now.Add(-extendInterval)) {
				if service.Extend(r.Context(), cookie.Value, now.Add(SessionTTL)) == nil {
					SetSessionCookie(w, cookie.Value, cookieSecure)
				}
			}

			ctx := context.WithValue(r.Context(), userIDKey, session.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func redirectToLogin(w http.ResponseWriter, r *http.Request) {
	target := "/login?next=" + url.QueryEscape(r.URL.RequestURI())
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", target)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// TokenFromRequest liest das Sitzungs-Token aus dem Cookie.
func TokenFromRequest(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil || cookie.Value == "" {
		return "", false
	}
	return cookie.Value, true
}

func SetSessionCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure folgt COOKIE_SECURE, im VPN über HTTP false
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func ClearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure folgt COOKIE_SECURE, im VPN über HTTP false
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// SafeNext lässt nur Pfade auf diesem Server als Weiterleitung zu.
func SafeNext(value string) string {
	// Browsers drop tabs and line breaks, so "/\t/host" would leave this server.
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") &&
		!strings.ContainsRune(value, '\\') && !strings.ContainsFunc(value, unicode.IsControl) {
		return value
	}
	return "/"
}
