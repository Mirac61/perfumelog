package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	minPasswordLength = 12
	maxPasswordLength = 128
)

// dummyHash ist ein Stand-in-Hash für Logins mit unbekannter E-Mail, damit
// die Antwortzeit nicht verrät, ob ein Konto existiert. Wird einmal erzeugt.
var dummyHash = sync.OnceValue(func() string {
	hash, _ := hashPassword("dummy")
	return hash
})

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

type UserStore interface {
	Create(ctx context.Context, user User) (int64, error)
	FindByEmail(ctx context.Context, email string) (User, error)
	Count(ctx context.Context) (int, error)
	First(ctx context.Context) (User, error)
	UpdatePassword(ctx context.Context, userID int64, passwordHash string) error
}

type SessionStore interface {
	Create(ctx context.Context, session Session) error
	Get(ctx context.Context, tokenHash []byte) (Session, error)
	Extend(ctx context.Context, tokenHash []byte, expiresAt time.Time) error
	Delete(ctx context.Context, tokenHash []byte) error
	DeleteAllByUser(ctx context.Context, userID int64) error
	DeleteExpired(ctx context.Context, now time.Time) error
}

type Service struct {
	users    UserStore
	sessions SessionStore
	hasher   *Hasher
}

func NewService(users UserStore, sessions SessionStore, hasher *Hasher) *Service {
	return &Service{users: users, sessions: sessions, hasher: hasher}
}

// Register legt das erste Konto an. Gibt es schon eins, ist die Registrierung zu.
func (s *Service) Register(ctx context.Context, email, password string) (User, error) {
	if len(password) < minPasswordLength || len(password) > maxPasswordLength {
		return User{}, ErrPasswordLength
	}

	// Schneller Weg ohne teuren Hash, wenn schon ein Konto da ist. Der
	// atomare Create (INSERT … WHERE NOT EXISTS) fängt zusätzlich zwei
	// gleichzeitige Registrierungen ab.
	count, err := s.users.Count(ctx)
	if err != nil {
		return User{}, err
	}
	if count > 0 {
		return User{}, ErrRegistrationClosed
	}

	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	user := User{
		Email:        normalizeEmail(email),
		PasswordHash: hash,
		CreatedAt:    time.Now().UTC(),
	}
	user.ID, err = s.users.Create(ctx, user)
	if err != nil {
		return User{}, err
	}
	return user, nil
}

// Login prüft E-Mail und Passwort und erzeugt eine neue Sitzung.
// Rückgabe: das Klartext-Token für das Cookie.
func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			_ = s.hasher.Verify(ctx, dummyHash(), password)
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("find user: %w", err)
	}

	if err := s.hasher.Verify(ctx, user.PasswordHash, password); err != nil {
		if errors.Is(err, ErrPasswordMismatch) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("verify password: %w", err)
	}

	token, hash, err := newSessionToken()
	if err != nil {
		return "", fmt.Errorf("session token: %w", err)
	}
	now := time.Now().UTC()
	if err := s.sessions.DeleteExpired(ctx, now); err != nil {
		return "", fmt.Errorf("delete expired sessions: %w", err)
	}
	if err := s.sessions.Create(ctx, Session{
		TokenHash: hash,
		UserID:    user.ID,
		CreatedAt: now,
		ExpiresAt: now.Add(SessionTTL),
	}); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return token, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.sessions.Delete(ctx, tokenHash(token))
}

func (s *Service) Validate(ctx context.Context, token string) (Session, error) {
	if token == "" {
		return Session{}, ErrNoSession
	}
	return s.sessions.Get(ctx, tokenHash(token))
}

func (s *Service) Extend(ctx context.Context, token string, expiresAt time.Time) error {
	return s.sessions.Extend(ctx, tokenHash(token), expiresAt)
}

// HasUsers sagt, ob schon mindestens ein Konto existiert (Setup läuft sonst noch).
func (s *Service) HasUsers(ctx context.Context) (bool, error) {
	count, err := s.users.Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ResetPassword setzt das Passwort des (einzigen) Kontos neu und beendet alle
// Sitzungen. Für `perfumelog set-password`.
func (s *Service) ResetPassword(ctx context.Context, password string) error {
	if len(password) < minPasswordLength || len(password) > maxPasswordLength {
		return ErrPasswordLength
	}

	user, err := s.users.First(ctx)
	if err != nil {
		return err
	}

	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	if err := s.users.UpdatePassword(ctx, user.ID, hash); err != nil {
		return err
	}
	return s.sessions.DeleteAllByUser(ctx, user.ID)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
