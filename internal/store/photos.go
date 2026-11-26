package store

import (
	"context"
	"database/sql"
	"errors"
	"perfumelog/internal/perfume"
)

func (s *PerfumeStore) photos(ctx context.Context, perfumeID int64) ([]perfume.Photo, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, perfume_id, file_name, origin, position, created_at FROM photos WHERE perfume_id = ?
		ORDER BY origin = 'source', position`, perfumeID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var photos []perfume.Photo
	for rows.Next() {
		photo, err := scanPhoto(rows)
		if err != nil {
			return nil, err
		}
		photos = append(photos, photo)
	}
	return photos, rows.Err()
}

// AddPhoto hängt ein Foto an und setzt die Position ans Ende.
func (s *PerfumeStore) AddPhoto(ctx context.Context, userID, perfumeID int64, photo perfume.Photo) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM perfumes WHERE id = ? AND user_id = ?`, perfumeID, userID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}

	var position int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) + 1 FROM photos WHERE perfume_id = ?`, perfumeID).Scan(&position); err != nil {
		return 0, err
	}

	res, err := tx.ExecContext(ctx,
		`INSERT INTO photos (perfume_id, file_name, origin, position, created_at) VALUES (?, ?, ?, ?, ?)`,
		perfumeID, photo.FileName, photo.Origin, position, formatTime(photo.CreatedAt))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

// Photo liefert ein Foto nur, wenn es dem Nutzer gehört.
func (s *PerfumeStore) Photo(ctx context.Context, userID, photoID int64) (perfume.Photo, error) {
	photo, err := scanPhoto(s.db.QueryRowContext(ctx, `
		SELECT p.id, p.perfume_id, p.file_name, p.origin, p.position, p.created_at
		FROM photos p JOIN perfumes f ON f.id = p.perfume_id
		WHERE p.id = ? AND f.user_id = ?`, photoID, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return perfume.Photo{}, ErrNotFound
	}
	if err != nil {
		return perfume.Photo{}, err
	}
	return photo, nil
}

// DeletePhoto löscht ein Foto und gibt es zurück (für die Datei-Bereinigung).
func (s *PerfumeStore) DeletePhoto(ctx context.Context, userID, photoID int64) (perfume.Photo, error) {
	photo, err := s.Photo(ctx, userID, photoID)
	if err != nil {
		return perfume.Photo{}, err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM photos WHERE id = ?`, photoID); err != nil {
		return perfume.Photo{}, err
	}
	return photo, nil
}

func scanPhoto(row scanner) (perfume.Photo, error) {
	var photo perfume.Photo
	var createdAt string
	err := row.Scan(&photo.ID, &photo.PerfumeID, &photo.FileName, &photo.Origin, &photo.Position, &createdAt)
	if err != nil {
		return perfume.Photo{}, err
	}
	photo.CreatedAt = parseTime(createdAt)
	return photo, nil
}
