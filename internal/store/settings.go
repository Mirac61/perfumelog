package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"perfumelog/internal/settings"
)

type SettingsStore struct {
	db *sql.DB
}

type Record struct {
	UserID         int64
	Theme          settings.Theme
	FragellaAPIKey []byte
}

func NewSettingsStore(db *sql.DB) *SettingsStore {
	return &SettingsStore{db: db}
}

func (s *SettingsStore) Get(ctx context.Context, userID int64) (Record, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT user_id, theme, fragella_api_key
		FROM user_settings
		WHERE user_id = ?`, userID)
	record, err := scanSettingsRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{UserID: userID, Theme: settings.ThemeSystem}, nil
	}
	if err != nil {
		return Record{}, fmt.Errorf("get settings for user %d: %w", userID, err)
	}
	return record, nil
}

func (s *SettingsStore) SaveTheme(ctx context.Context, userID int64, theme settings.Theme) error {
	if !theme.Valid() {
		return fmt.Errorf("save theme: invalid theme %q", theme)
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, theme)
		VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET theme = excluded.theme`, userID, theme)
	if err != nil {
		return fmt.Errorf("save theme for user %d: %w", userID, err)
	}
	return nil
}

func (s *SettingsStore) SaveFragellaAPIKey(ctx context.Context, userID int64, ciphertext []byte) error {
	if len(ciphertext) == 0 {
		return errors.New("save Fragella API key: ciphertext is empty")
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, fragella_api_key)
		VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET fragella_api_key = excluded.fragella_api_key`, userID, ciphertext)
	if err != nil {
		return fmt.Errorf("save Fragella API key for user %d: %w", userID, err)
	}
	return nil
}

func (s *SettingsStore) DeleteFragellaAPIKey(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE user_settings
		SET fragella_api_key = NULL
		WHERE user_id = ?`, userID)
	if err != nil {
		return fmt.Errorf("delete Fragella API key for user %d: %w", userID, err)
	}
	return nil
}

func (s *SettingsStore) All(ctx context.Context) ([]Record, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT user_id, theme, fragella_api_key
		FROM user_settings
		ORDER BY user_id`)
	if err != nil {
		return nil, fmt.Errorf("list settings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var records []Record
	for rows.Next() {
		record, err := scanSettingsRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("list settings: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list settings: %w", err)
	}
	return records, nil
}

func scanSettingsRecord(row scanner) (Record, error) {
	var record Record
	var theme string
	if err := row.Scan(&record.UserID, &theme, &record.FragellaAPIKey); err != nil {
		return Record{}, err
	}

	record.Theme = settings.Theme(theme)
	if !record.Theme.Valid() {
		return Record{}, fmt.Errorf("invalid stored theme %q", theme)
	}
	return record, nil
}
