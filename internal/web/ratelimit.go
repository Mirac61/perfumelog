package web

import (
	"net"
	"net/http"
	"perfumelog/internal/auth"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/httprate"
)

// clientIPKey baut den Rate-Limit-Schlüssel aus r.RemoteAddr. Es gibt keinen
// Proxy, X-Forwarded-For und X-Real-IP bleiben unberücksichtigt (architektur.md).
func clientIPKey(r *http.Request) (string, error) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return httprate.CanonicalizeIP(host), nil
}

// postLimit begrenzt alle POST-Anfragen je IP (60 pro Minute).
func postLimit(next http.Handler) http.Handler {
	limiter := httprate.LimitBy(60, time.Minute, clientIPKey)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}
		limiter(next).ServeHTTP(w, r)
	})
}

// pageViewLimit begrenzt Seitenaufrufe je IP (300 pro Minute), ohne /assets.
func pageViewLimit(next http.Handler) http.Handler {
	limiter := httprate.LimitBy(300, time.Minute, clientIPKey)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || strings.HasPrefix(r.URL.Path, "/assets/") {
			next.ServeHTTP(w, r)
			return
		}
		limiter(next).ServeHTTP(w, r)
	})
}

// registerLimit begrenzt die Registrierung je IP (5 pro Stunde).
func registerLimit(next http.Handler) http.Handler {
	return httprate.LimitBy(5, time.Hour, clientIPKey)(next)
}

// photoUploadLimit begrenzt Foto-Uploads je Konto (30 pro 10 Minuten).
func photoUploadLimit(next http.Handler) http.Handler {
	limiter := httprate.LimitBy(30, 10*time.Minute, func(r *http.Request) (string, error) {
		userID, _ := auth.UserIDFrom(r.Context())
		return "user:" + strconv.FormatInt(userID, 10), nil
	})
	return limiter(next)
}

const (
	maxLoginFailures = 5
	lockoutDuration  = 5 * time.Minute
)

// loginLockout zählt fehlgeschlagene Logins je IP und je Konto. Der Nullwert
// ist nicht benutzbar, immer über newLoginLockout erzeugen.
type loginLockout struct {
	mu       sync.Mutex
	attempts map[string]*loginAttempt
	now      func() time.Time
}

type loginAttempt struct {
	count int
	until time.Time
}

func newLoginLockout() *loginLockout {
	return &loginLockout{attempts: make(map[string]*loginAttempt)}
}

func (l *loginLockout) clock() time.Time {
	if l.now != nil {
		return l.now()
	}
	return time.Now()
}

// locked liefert die Restdauer der Sperre (0: nicht gesperrt).
func (l *loginLockout) locked(keys ...string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	var remaining time.Duration
	for _, key := range keys {
		if attempt := l.attempts[key]; attempt != nil {
			remaining = max(remaining, attempt.until.Sub(l.clock()))
		}
	}
	return remaining
}

func (l *loginLockout) fail(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, key := range keys {
		attempt := l.attempts[key]
		if attempt == nil {
			attempt = &loginAttempt{}
			l.attempts[key] = attempt
		}
		attempt.count++
		if attempt.count >= maxLoginFailures {
			attempt.count = 0
			attempt.until = l.clock().Add(lockoutDuration)
		}
	}
}

func (l *loginLockout) reset(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, key := range keys {
		delete(l.attempts, key)
	}
}

// loginKeys liefert IP und normalisierte E-Mail als Schlüssel.
func loginKeys(r *http.Request, email string) []string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return []string{"ip:" + host, "mail:" + strings.ToLower(strings.TrimSpace(email))}
}
