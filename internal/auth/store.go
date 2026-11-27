package auth

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

// SQLiteUserStore speichert Konten in der Tabelle users.
type SQLiteUserStore struct {
	db *sql.DB
}

func NewSQLiteUserStore(db *sql.DB) *SQLiteUserStore {
	return &SQLiteUserStore{db: db}
}

// Create legt das erste Konto an. Ein einzelnes Statement, also atomar:
// Nur wer als Erster durchkommt, bekommt ein Konto.
func (s *SQLiteUserStore) Create(ctx context.Context, user User) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO users (email, password_hash, created_at)
		SELECT ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM users)`,
		user.Email, user.PasswordHash, formatTime(user.CreatedAt))
	if err != nil {
		return 0, err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return 0, ErrRegistrationClosed
	}
	return res.LastInsertId()
}

func (s *SQLiteUserStore) FindByEmail(ctx context.Context, email string) (User, error) {
	var user User
	var createdAt string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, created_at FROM users WHERE email = ?`, email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, err
	}
	if user.CreatedAt, err = time.Parse(time.RFC3339, createdAt); err != nil {
		return User{}, err
	}
	return user, nil
}

func (s *SQLiteUserStore) Count(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}

func (s *SQLiteUserStore) First(ctx context.Context) (User, error) {
	var user User
	var createdAt string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, created_at FROM users ORDER BY id LIMIT 1`).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, err
	}
	if user.CreatedAt, err = time.Parse(time.RFC3339, createdAt); err != nil {
		return User{}, err
	}
	return user, nil
}

func (s *SQLiteUserStore) UpdatePassword(ctx context.Context, userID int64, passwordHash string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, passwordHash, userID)
	if err != nil {
		return err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrUserNotFound
	}
	return nil
}

// SQLiteSessionStore speichert Sitzungen in der Tabelle sessions.
type SQLiteSessionStore struct {
	db *sql.DB
}

func NewSQLiteSessionStore(db *sql.DB) *SQLiteSessionStore {
	return &SQLiteSessionStore{db: db}
}

func (s *SQLiteSessionStore) Create(ctx context.Context, session Session) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		hex.EncodeToString(session.TokenHash), session.UserID,
		formatTime(session.CreatedAt), formatTime(session.ExpiresAt))
	return err
}

func (s *SQLiteSessionStore) Get(ctx context.Context, tokenHash []byte) (Session, error) {
	var session Session
	var createdAt, expiresAt string
	err := s.db.QueryRowContext(ctx,
		`SELECT user_id, created_at, expires_at FROM sessions WHERE token_hash = ? AND expires_at > ?`,
		hex.EncodeToString(tokenHash), formatTime(time.Now().UTC())).
		Scan(&session.UserID, &createdAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNoSession
	}
	if err != nil {
		return Session{}, err
	}

	session.TokenHash = tokenHash
	if session.CreatedAt, err = time.Parse(time.RFC3339, createdAt); err != nil {
		return Session{}, err
	}
	if session.ExpiresAt, err = time.Parse(time.RFC3339, expiresAt); err != nil {
		return Session{}, err
	}
	return session, nil
}

func (s *SQLiteSessionStore) Extend(ctx context.Context, tokenHash []byte, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE sessions SET expires_at = ? WHERE token_hash = ?`,
		formatTime(expiresAt), hex.EncodeToString(tokenHash))
	return err
}

func (s *SQLiteSessionStore) Delete(ctx context.Context, tokenHash []byte) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, hex.EncodeToString(tokenHash))
	return err
}

func (s *SQLiteSessionStore) DeleteAllByUser(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func (s *SQLiteSessionStore) DeleteExpired(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, formatTime(now))
	return err
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}
