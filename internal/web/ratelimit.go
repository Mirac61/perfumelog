package web

import (
	"fmt"
	"math"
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
	limiter := limit(60, time.Minute, clientIPKey)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}
		limiter(next).ServeHTTP(w, r)
	})
}

// pageViewLimit begrenzt Seitenaufrufe je IP (300 pro Minute), ohne /assets und /photos.
func pageViewLimit(next http.Handler) http.Handler {
	limiter := limit(300, time.Minute, clientIPKey)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isFile := strings.HasPrefix(r.URL.Path, "/assets/") || strings.HasPrefix(r.URL.Path, "/photos/")
		if r.Method != http.MethodGet || isFile {
			next.ServeHTTP(w, r)
			return
		}
		limiter(next).ServeHTTP(w, r)
	})
}

// registerLimit begrenzt die Registrierung je IP (5 pro Stunde).
func registerLimit(next http.Handler) http.Handler {
	return limit(5, time.Hour, clientIPKey)(next)
}

// newPhotoUploadLimiter begrenzt Foto-Uploads je Konto (30 pro 10 Minuten).
func newPhotoUploadLimiter() *httprate.RateLimiter {
	return httprate.NewRateLimiter(30, 10*time.Minute, httprate.WithKeyFuncs(accountKey), httprate.WithLimitHandler(tooManyRequests))
}

// lookupLimit begrenzt die Duftdaten-Suche je Konto (10 pro Minute).
func lookupLimit() func(http.Handler) http.Handler {
	return limit(10, time.Minute, accountKey)
}

func accountKey(r *http.Request) (string, error) {
	userID, _ := auth.UserIDFrom(r.Context())
	return "user:" + strconv.FormatInt(userID, 10), nil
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
	count      int
	until      time.Time
	lastFailed time.Time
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

	now := l.clock()
	l.forgetOld(now)
	for _, key := range keys {
		attempt := l.attempts[key]
		if attempt == nil {
			attempt = &loginAttempt{}
			l.attempts[key] = attempt
		}
		attempt.count++
		attempt.lastFailed = now
		if attempt.count >= maxLoginFailures {
			attempt.count = 0
			attempt.until = now.Add(lockoutDuration)
		}
	}
}

// forgetOld drops failures older than a lock lasts, so the map cannot grow for ever. Needs l.mu.
func (l *loginLockout) forgetOld(now time.Time) {
	for key, attempt := range l.attempts {
		if now.Sub(attempt.lastFailed) > lockoutDuration {
			delete(l.attempts, key)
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

func lockoutMessage(remaining time.Duration) string {
	minutes := int(math.Ceil(remaining.Minutes()))
	if minutes == 1 {
		return "Zu viele Fehlversuche. Versuch es in 1 Minute noch einmal."
	}
	return fmt.Sprintf("Zu viele Fehlversuche. Versuch es in %d Minuten noch einmal.", minutes)
}

// loginKeys liefert IP und normalisierte E-Mail als Schlüssel.
func loginKeys(r *http.Request, email string) []string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return []string{"ip:" + host, "mail:" + strings.ToLower(strings.TrimSpace(email))}
}
