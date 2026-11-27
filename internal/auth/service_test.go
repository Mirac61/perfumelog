package auth_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"perfumelog/internal/auth"
	"perfumelog/internal/store"
	"testing"
	"time"
)

func newTestService(t *testing.T) *auth.Service {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store öffnen: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return auth.NewService(
		auth.NewSQLiteUserStore(database.DB()),
		auth.NewSQLiteSessionStore(database.DB()),
		auth.NewHasher(),
	)
}

func TestRegisterLoginValidate(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	if _, err := service.Register(ctx, "test@example.com", "ein langes passwort"); err != nil {
		t.Fatalf("Register: %v", err)
	}

	token, err := service.Login(ctx, "test@example.com", "ein langes passwort")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if token == "" {
		t.Fatal("Login = leeres Token, want nicht leer")
	}

	session, err := service.Validate(ctx, token)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if session.UserID == 0 {
		t.Fatal("Validate = UserID 0, want > 0")
	}

	if err := service.Logout(ctx, token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err := service.Validate(ctx, token); !errors.Is(err, auth.ErrNoSession) {
		t.Fatalf("Validate nach Logout = %v, want ErrNoSession", err)
	}
}

func TestLoginWrongData(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	if _, err := service.Register(ctx, "test@example.com", "ein langes passwort"); err != nil {
		t.Fatalf("Register: %v", err)
	}

	tests := []struct {
		name     string
		email    string
		password string
	}{
		{"falsches passwort", "test@example.com", "falsches passwort"},
		{"unbekannte e-mail", "unbekannt@example.com", "ein langes passwort"},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := service.Login(ctx, testCase.email, testCase.password); !errors.Is(err, auth.ErrInvalidCredentials) {
				t.Fatalf("Login = %v, want ErrInvalidCredentials", err)
			}
		})
	}
}

func TestRegisterClosed(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	if _, err := service.Register(ctx, "test@example.com", "ein langes passwort"); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if _, err := service.Register(ctx, "zweiter@example.com", "noch ein passwort"); !errors.Is(err, auth.ErrRegistrationClosed) {
		t.Fatalf("Register = %v, want ErrRegistrationClosed", err)
	}
}

func TestRegisterPasswordLength(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	longPassword := make([]byte, maxTestPassword+1)

	tests := []struct {
		name     string
		password string
	}{
		{"zu kurz", "kurz"},
		{"zu lang", string(longPassword)},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := service.Register(ctx, "test@example.com", testCase.password); !errors.Is(err, auth.ErrPasswordLength) {
				t.Fatalf("Register = %v, want ErrPasswordLength", err)
			}
		})
	}
}

func TestResetPassword(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	if _, err := service.Register(ctx, "test@example.com", "ein langes passwort"); err != nil {
		t.Fatalf("Register: %v", err)
	}
	token, err := service.Login(ctx, "test@example.com", "ein langes passwort")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	if err := service.ResetPassword(ctx, "ein ganz neues passwort"); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}

	if _, err := service.Validate(ctx, token); !errors.Is(err, auth.ErrNoSession) {
		t.Fatalf("Validate nach Reset = %v, want ErrNoSession", err)
	}
	if _, err := service.Login(ctx, "test@example.com", "ein ganz neues passwort"); err != nil {
		t.Fatalf("Login mit neuem Passwort: %v", err)
	}
	if _, err := service.Login(ctx, "test@example.com", "ein langes passwort"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("Login mit altem Passwort = %v, want ErrInvalidCredentials", err)
	}
}

func TestCreateConcurrent(t *testing.T) {
	database, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store öffnen: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	userStore := auth.NewSQLiteUserStore(database.DB())
	ctx := context.Background()

	const count = 10
	results := make(chan error, count)
	for i := range count {
		go func() {
			_, err := userStore.Create(ctx, auth.User{
				Email:        fmt.Sprintf("user%d@example.com", i),
				PasswordHash: "x",
				CreatedAt:    time.Now().UTC(),
			})
			results <- err
		}()
	}

	successes := 0
	closed := 0
	for range count {
		err := <-results
		switch {
		case err == nil:
			successes++
		case errors.Is(err, auth.ErrRegistrationClosed):
			closed++
		default:
			t.Fatalf("Create = %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successes = %d, want 1", successes)
	}
	if closed != count-1 {
		t.Fatalf("closed = %d, want %d", closed, count-1)
	}
}

// maxTestPassword liegt knapp über der erlaubten Höchstlänge.
const maxTestPassword = 128

func TestExpiredSessionIsRejected(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	if _, err := service.Register(ctx, "test@example.com", "ein langes passwort"); err != nil {
		t.Fatalf("register: %v", err)
	}
	token, err := service.Login(ctx, "test@example.com", "ein langes passwort")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	if err := service.Extend(ctx, token, time.Now().UTC().Add(-time.Minute)); err != nil {
		t.Fatalf("expire: %v", err)
	}

	if _, err := service.Validate(ctx, token); !errors.Is(err, auth.ErrNoSession) {
		t.Errorf("got error %v, want ErrNoSession", err)
	}
}

func TestLoginDeletesExpiredSessions(t *testing.T) {
	database, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	service := auth.NewService(
		auth.NewSQLiteUserStore(database.DB()),
		auth.NewSQLiteSessionStore(database.DB()),
		auth.NewHasher(),
	)
	ctx := context.Background()
	if _, err := service.Register(ctx, "test@example.com", "ein langes passwort"); err != nil {
		t.Fatalf("register: %v", err)
	}
	expiredToken, err := service.Login(ctx, "test@example.com", "ein langes passwort")
	if err != nil {
		t.Fatalf("first login: %v", err)
	}
	if err := service.Extend(ctx, expiredToken, time.Now().UTC().Add(-time.Minute)); err != nil {
		t.Fatalf("expire: %v", err)
	}

	if _, err := service.Login(ctx, "test@example.com", "ein langes passwort"); err != nil {
		t.Fatalf("second login: %v", err)
	}

	var count int
	if err := database.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&count); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 1 {
		t.Errorf("got %d sessions, want 1", count)
	}
}
