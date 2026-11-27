package web

import (
	"net"
	"net/http"
	"strings"
)

const csp = "default-src 'self'; img-src 'self' blob:; style-src-attr 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'"

// securityHeaders setzt die Webschutz-Header aus docs/architektur.md.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Nicht "no-referrer": Dann ist Origin bei eigenen Formularen "null" und der CSRF-Schutz blockt sie über HTTP.
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// hostCheck weist Anfragen mit fremdem Host-Header ab.
func hostCheck(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostAllowed(allowed, r.Host) {
			http.Error(w, "unbekannter Host", http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// crossOriginProtection wehrt CSRF ab, indem nicht-sichere Cross-Origin-
// Anfragen verworfen werden (Sec-Fetch-Site bzw. Origin gegen Host).
func crossOriginProtection(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	return protection.Handler(next)
}

func hostAllowed(allowed []string, host string) bool {
	hostname := stripPort(host)
	for _, entry := range allowed {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if strings.EqualFold(entry, host) || strings.EqualFold(stripPort(entry), hostname) {
			return true
		}
	}
	return false
}

func stripPort(host string) string {
	if hostname, _, err := net.SplitHostPort(host); err == nil {
		return hostname
	}
	return host
}
