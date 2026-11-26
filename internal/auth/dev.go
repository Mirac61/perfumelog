package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

const devEmail = "dev@localhost"

// SkipLogin meldet jede Anfrage als erstes Konto an. Nur für die Entwicklung,
// LoadConfig erlaubt das ausschließlich auf einer Loopback-Adresse.
func SkipLogin(service *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, err := service.devUserID(r.Context())
			if err != nil {
				slog.Error("dev ohne login", "error", err)
				http.Error(w, "interner Fehler", http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func (s *Service) devUserID(ctx context.Context) (int64, error) {
	user, err := s.users.First(ctx)
	if err == nil {
		return user.ID, nil
	}
	if !errors.Is(err, ErrUserNotFound) {
		return 0, fmt.Errorf("find dev user: %w", err)
	}

	// Niemand braucht dieses Passwort. Wer sich doch anmelden will, setzt eines mit set-password.
	user, err = s.Register(ctx, devEmail, rand.Text())
	if err != nil {
		return 0, fmt.Errorf("create dev user: %w", err)
	}
	return user.ID, nil
}
