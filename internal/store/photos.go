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
		ORDER BY position, id`, perfumeID)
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

func (s *PerfumeStore) loadAllPhotos(ctx context.Context, userID int64, byID map[int64]*perfume.Perfume) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.id, p.perfume_id, p.file_name, p.origin, p.position, p.created_at
		FROM photos p JOIN perfumes f ON f.id = p.perfume_id
		WHERE f.user_id = ?
		ORDER BY p.perfume_id, p.position, p.id`, userID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		photo, err := scanPhoto(rows)
		if err != nil {
			return err
		}
		if target := byID[photo.PerfumeID]; target != nil {
			target.Photos = append(target.Photos, photo)
		}
	}
	return rows.Err()
}

const sourcePhotoBasePosition = 1000

// AddPhoto appends a photo. Source images start at 1000 so own uploads automatically appear first.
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

	basePosition := -1
	if photo.Origin == perfume.PhotoOriginSource {
		basePosition = sourcePhotoBasePosition - 1
	}

	var position int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), ?) + 1 FROM photos WHERE perfume_id = ? AND origin = ?`,
		basePosition, perfumeID, photo.Origin).Scan(&position); err != nil {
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

// SetCoverPhoto moves a photo to the front of its perfume's gallery.
func (s *PerfumeStore) SetCoverPhoto(ctx context.Context, userID, photoID int64) (perfume.Photo, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return perfume.Photo{}, err
	}
	defer func() { _ = tx.Rollback() }()

	photo, err := scanPhoto(tx.QueryRowContext(ctx, `
		SELECT p.id, p.perfume_id, p.file_name, p.origin, p.position, p.created_at
		FROM photos p JOIN perfumes f ON f.id = p.perfume_id
		WHERE p.id = ? AND f.user_id = ?`, photoID, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return perfume.Photo{}, ErrNotFound
	}
	if err != nil {
		return perfume.Photo{}, err
	}

	var nextFront int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MIN(position), 0) - 1 FROM photos WHERE perfume_id = ?`, photo.PerfumeID).Scan(&nextFront); err != nil {
		return perfume.Photo{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE photos SET position = ? WHERE id = ?`, nextFront, photoID); err != nil {
		return perfume.Photo{}, err
	}
	if err := tx.Commit(); err != nil {
		return perfume.Photo{}, err
	}
	photo.Position = nextFront
	return photo, nil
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
