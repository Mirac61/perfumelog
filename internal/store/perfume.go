package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"perfumelog/internal/perfume"
	"time"
)

var ErrNotFound = errors.New("store: nicht gefunden")

const perfumeColumns = `id, user_id, name, brand, concentration, release_year, bottle_kind, size_ml,
	remaining_ml, fill_level, listed_sillage, own_sillage, listed_longevity, own_longevity, liking,
	personal_note, reference_url, main_direction, dupe_of_name, dupe_of_brand, source, source_reference,
	source_fetched_at, created_at, updated_at`

type PerfumeStore struct {
	db *sql.DB
}

func NewPerfumeStore(db *sql.DB) *PerfumeStore {
	return &PerfumeStore{db: db}
}

func (s *PerfumeStore) Create(ctx context.Context, userID int64, p perfume.Perfume) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO perfumes (user_id, name, brand, concentration, release_year, bottle_kind, size_ml,
			remaining_ml, fill_level, listed_sillage, own_sillage, listed_longevity, own_longevity, liking,
			personal_note, reference_url, main_direction, dupe_of_name, dupe_of_brand, source, source_reference,
			source_fetched_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, p.Name, p.Brand, p.Concentration, p.ReleaseYear, p.BottleKind, p.SizeML,
		nullLevel(p.RemainingML), p.FillLevel, nullLevel(p.ListedSillage), nullLevel(p.OwnSillage),
		nullLevel(p.ListedLongevity), nullLevel(p.OwnLongevity), nullLevel(p.Liking),
		p.PersonalNote, p.ReferenceURL, p.MainDirection, p.DupeOfName, p.DupeOfBrand,
		p.Source, p.SourceReference, formatTime(p.SourceFetchedAt),
		formatTime(p.CreatedAt), formatTime(p.UpdatedAt))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := insertNotes(ctx, tx, id, p.Notes); err != nil {
		return 0, err
	}
	if err := insertTags(ctx, tx, id, p.Tags); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *PerfumeStore) Get(ctx context.Context, userID, perfumeID int64) (perfume.Perfume, error) {
	p, err := scanPerfume(s.db.QueryRowContext(ctx,
		`SELECT `+perfumeColumns+` FROM perfumes WHERE id = ? AND user_id = ?`, perfumeID, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return perfume.Perfume{}, ErrNotFound
	}
	if err != nil {
		return perfume.Perfume{}, err
	}

	p.Notes, err = s.notes(ctx, perfumeID)
	if err != nil {
		return perfume.Perfume{}, err
	}
	p.Tags, err = s.tags(ctx, perfumeID)
	if err != nil {
		return perfume.Perfume{}, err
	}
	p.Photos, err = s.photos(ctx, perfumeID)
	if err != nil {
		return perfume.Perfume{}, err
	}
	return p, nil
}

func (s *PerfumeStore) List(ctx context.Context, userID int64) ([]perfume.Perfume, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+perfumeColumns+` FROM perfumes WHERE user_id = ? ORDER BY name COLLATE NOCASE, brand COLLATE NOCASE`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var perfumes []perfume.Perfume
	for rows.Next() {
		p, err := scanPerfume(rows)
		if err != nil {
			return nil, err
		}
		perfumes = append(perfumes, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.addDetails(ctx, userID, perfumes); err != nil {
		return nil, err
	}
	return perfumes, nil
}

func (s *PerfumeStore) addDetails(ctx context.Context, userID int64, perfumes []perfume.Perfume) error {
	if len(perfumes) == 0 {
		return nil
	}

	byID := make(map[int64]*perfume.Perfume, len(perfumes))
	for i := range perfumes {
		byID[perfumes[i].ID] = &perfumes[i]
	}

	if err := s.loadAllNotes(ctx, userID, byID); err != nil {
		return fmt.Errorf("list notes: %w", err)
	}
	if err := s.loadAllTags(ctx, userID, byID); err != nil {
		return fmt.Errorf("list tags: %w", err)
	}
	if err := s.loadAllPhotos(ctx, userID, byID); err != nil {
		return fmt.Errorf("list photos: %w", err)
	}
	return nil
}

func (s *PerfumeStore) loadAllNotes(ctx context.Context, userID int64, byID map[int64]*perfume.Perfume) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT n.perfume_id, n.layer, n.position, n.name
		FROM perfume_notes n JOIN perfumes f ON f.id = n.perfume_id
		WHERE f.user_id = ?
		ORDER BY n.perfume_id, n.position`, userID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var perfumeID int64
		var note perfume.Note
		if err := rows.Scan(&perfumeID, &note.Layer, &note.Position, &note.Name); err != nil {
			return err
		}
		if target := byID[perfumeID]; target != nil {
			target.Notes = append(target.Notes, note)
		}
	}
	return rows.Err()
}

func (s *PerfumeStore) loadAllTags(ctx context.Context, userID int64, byID map[int64]*perfume.Perfume) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.perfume_id, t.kind, t.value
		FROM perfume_tags t JOIN perfumes f ON f.id = t.perfume_id
		WHERE f.user_id = ?
		ORDER BY t.perfume_id, t.kind, t.value`, userID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var perfumeID int64
		var tag perfume.Tag
		if err := rows.Scan(&perfumeID, &tag.Kind, &tag.Value); err != nil {
			return err
		}
		if target := byID[perfumeID]; target != nil {
			target.Tags = append(target.Tags, tag)
		}
	}
	return rows.Err()
}

func (s *PerfumeStore) Update(ctx context.Context, userID int64, p perfume.Perfume) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		UPDATE perfumes SET name = ?, brand = ?, concentration = ?, release_year = ?, bottle_kind = ?,
			size_ml = ?, remaining_ml = ?, fill_level = ?, listed_sillage = ?, own_sillage = ?, listed_longevity = ?,
			own_longevity = ?, liking = ?, personal_note = ?, reference_url = ?, main_direction = ?,
			dupe_of_name = ?, dupe_of_brand = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`,
		p.Name, p.Brand, p.Concentration, p.ReleaseYear, p.BottleKind, p.SizeML,
		nullLevel(p.RemainingML), p.FillLevel, nullLevel(p.ListedSillage), nullLevel(p.OwnSillage),
		nullLevel(p.ListedLongevity), nullLevel(p.OwnLongevity), nullLevel(p.Liking),
		p.PersonalNote, p.ReferenceURL, p.MainDirection, p.DupeOfName, p.DupeOfBrand,
		formatTime(p.UpdatedAt), p.ID, userID)
	if err != nil {
		return err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM perfume_notes WHERE perfume_id = ?`, p.ID); err != nil {
		return err
	}
	if err := insertNotes(ctx, tx, p.ID, p.Notes); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM perfume_tags WHERE perfume_id = ?`, p.ID); err != nil {
		return err
	}
	if err := insertTags(ctx, tx, p.ID, p.Tags); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PerfumeStore) SetFillLevel(ctx context.Context, userID, perfumeID int64, level perfume.FillLevel, remainingML *int, now time.Time) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE perfumes SET fill_level = ?, remaining_ml = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		level, nullLevel(remainingML), formatTime(now), perfumeID, userID)
	if err != nil {
		return fmt.Errorf("set fill level: %w", err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PerfumeStore) SetScales(ctx context.Context, userID, perfumeID int64, scales perfume.Scales, now time.Time) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE perfumes SET listed_sillage = ?, own_sillage = ?, listed_longevity = ?, own_longevity = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`,
		nullLevel(scales.ListedSillage), nullLevel(scales.OwnSillage),
		nullLevel(scales.ListedLongevity), nullLevel(scales.OwnLongevity),
		formatTime(now), perfumeID, userID)
	if err != nil {
		return fmt.Errorf("set scales: %w", err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PerfumeStore) Delete(ctx context.Context, userID, perfumeID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM perfumes WHERE id = ? AND user_id = ?`, perfumeID, userID)
	if err != nil {
		return err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PerfumeStore) notes(ctx context.Context, perfumeID int64) ([]perfume.Note, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT layer, position, name FROM perfume_notes WHERE perfume_id = ? ORDER BY position`, perfumeID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var notes []perfume.Note
	for rows.Next() {
		var note perfume.Note
		if err := rows.Scan(&note.Layer, &note.Position, &note.Name); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, rows.Err()
}

func (s *PerfumeStore) tags(ctx context.Context, perfumeID int64) ([]perfume.Tag, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT kind, value FROM perfume_tags WHERE perfume_id = ? ORDER BY kind, value`, perfumeID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var tags []perfume.Tag
	for rows.Next() {
		var tag perfume.Tag
		if err := rows.Scan(&tag.Kind, &tag.Value); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func insertNotes(ctx context.Context, tx *sql.Tx, perfumeID int64, notes []perfume.Note) error {
	for position, note := range notes {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO perfume_notes (perfume_id, layer, position, name) VALUES (?, ?, ?, ?)`,
			perfumeID, note.Layer, position, note.Name); err != nil {
			return err
		}
	}
	return nil
}

func insertTags(ctx context.Context, tx *sql.Tx, perfumeID int64, tags []perfume.Tag) error {
	for _, tag := range tags {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO perfume_tags (perfume_id, kind, value) VALUES (?, ?, ?)`,
			perfumeID, tag.Kind, tag.Value); err != nil {
			return err
		}
	}
	return nil
}

func nullLevel(level *int) any {
	if level == nil {
		return nil
	}
	return *level
}

type scanner interface {
	Scan(dest ...any) error
}

func scanPerfume(row scanner) (perfume.Perfume, error) {
	var p perfume.Perfume
	var fetchedAt, createdAt, updatedAt string
	err := row.Scan(&p.ID, &p.UserID, &p.Name, &p.Brand, &p.Concentration, &p.ReleaseYear,
		&p.BottleKind, &p.SizeML, &p.RemainingML, &p.FillLevel, &p.ListedSillage, &p.OwnSillage,
		&p.ListedLongevity, &p.OwnLongevity, &p.Liking, &p.PersonalNote, &p.ReferenceURL,
		&p.MainDirection, &p.DupeOfName, &p.DupeOfBrand, &p.Source, &p.SourceReference, &fetchedAt, &createdAt, &updatedAt)
	if err != nil {
		return perfume.Perfume{}, fmt.Errorf("perfume scannen: %w", err)
	}
	p.SourceFetchedAt = parseTime(fetchedAt)
	p.CreatedAt = parseTime(createdAt)
	p.UpdatedAt = parseTime(updatedAt)
	return p, nil
}
