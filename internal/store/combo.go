package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"perfumelog/internal/perfume"
	"strings"
	"time"
)

var ErrComboDuplicate = errors.New("Diese Kombi gibt es schon") //nolint:staticcheck

const comboColumns = `id, user_id, first_perfume_id, second_perfume_id, rating, note, created_at, updated_at`

type ComboStore struct {
	db       *sql.DB
	perfumes *PerfumeStore
}

func NewComboStore(db *sql.DB, perfumes *PerfumeStore) *ComboStore {
	return &ComboStore{db: db, perfumes: perfumes}
}

func (s *ComboStore) Create(ctx context.Context, userID int64, combo perfume.Combo) (int64, error) {
	if err := s.checkBothOwned(ctx, userID, combo.FirstPerfumeID, combo.SecondPerfumeID); err != nil {
		return 0, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	if combo.CreatedAt.IsZero() {
		combo.CreatedAt = now
	}
	if combo.UpdatedAt.IsZero() {
		combo.UpdatedAt = now
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO combos (user_id, first_perfume_id, second_perfume_id, rating, note, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, combo.FirstPerfumeID, combo.SecondPerfumeID, nullLevel(combo.Rating), combo.Note,
		formatTime(combo.CreatedAt), formatTime(combo.UpdatedAt))
	if err != nil {
		if isUniqueViolation(err) {
			return 0, ErrComboDuplicate
		}
		return 0, fmt.Errorf("create combo: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := insertComboTags(ctx, tx, id, combo.Tags); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *ComboStore) Update(ctx context.Context, userID int64, combo perfume.Combo) error {
	if err := s.checkBothOwned(ctx, userID, combo.FirstPerfumeID, combo.SecondPerfumeID); err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	combo.UpdatedAt = now

	res, err := tx.ExecContext(ctx, `
		UPDATE combos
		SET first_perfume_id = ?, second_perfume_id = ?, rating = ?, note = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`,
		combo.FirstPerfumeID, combo.SecondPerfumeID, nullLevel(combo.Rating), combo.Note,
		formatTime(combo.UpdatedAt), combo.ID, userID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrComboDuplicate
		}
		return fmt.Errorf("update combo: %w", err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM combo_tags WHERE combo_id = ?`, combo.ID); err != nil {
		return err
	}
	if err := insertComboTags(ctx, tx, combo.ID, combo.Tags); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *ComboStore) Get(ctx context.Context, userID, comboID int64) (perfume.Combo, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+comboColumns+` FROM combos WHERE id = ? AND user_id = ?`, comboID, userID)

	combo, err := scanCombo(row)
	if errors.Is(err, sql.ErrNoRows) {
		return perfume.Combo{}, ErrNotFound
	}
	if err != nil {
		return perfume.Combo{}, err
	}

	combo.Tags, err = s.tags(ctx, combo.ID)
	if err != nil {
		return perfume.Combo{}, err
	}

	combo.FirstPerfume, err = s.perfumes.Get(ctx, userID, combo.FirstPerfumeID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return perfume.Combo{}, err
	}
	combo.SecondPerfume, err = s.perfumes.Get(ctx, userID, combo.SecondPerfumeID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return perfume.Combo{}, err
	}

	return combo, nil
}

func (s *ComboStore) GetByPair(ctx context.Context, userID, firstID, secondID int64) (perfume.Combo, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		SELECT id FROM combos
		WHERE user_id = ? AND (
			(first_perfume_id = ? AND second_perfume_id = ?) OR
			(first_perfume_id = ? AND second_perfume_id = ?)
		)`, userID, firstID, secondID, secondID, firstID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return perfume.Combo{}, ErrNotFound
	}
	if err != nil {
		return perfume.Combo{}, err
	}
	return s.Get(ctx, userID, id)
}

func (s *ComboStore) List(ctx context.Context, userID int64) ([]perfume.Combo, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+comboColumns+` FROM combos WHERE user_id = ? ORDER BY rating DESC NULLS LAST, created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var combos []perfume.Combo
	for rows.Next() {
		combo, err := scanCombo(rows)
		if err != nil {
			return nil, err
		}
		combos = append(combos, combo)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(combos) == 0 {
		return nil, nil
	}

	allPerfumes, err := s.perfumes.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	perfumeByID := make(map[int64]perfume.Perfume, len(allPerfumes))
	for _, p := range allPerfumes {
		perfumeByID[p.ID] = p
	}

	tagsByCombo, err := s.allTags(ctx, userID)
	if err != nil {
		return nil, err
	}

	for i := range combos {
		combos[i].Tags = tagsByCombo[combos[i].ID]
		combos[i].FirstPerfume = perfumeByID[combos[i].FirstPerfumeID]
		combos[i].SecondPerfume = perfumeByID[combos[i].SecondPerfumeID]
	}

	return combos, nil
}

func (s *ComboStore) ListForPerfume(ctx context.Context, userID, perfumeID int64) ([]perfume.Combo, error) {
	all, err := s.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	var matches []perfume.Combo
	for _, combo := range all {
		if combo.FirstPerfumeID == perfumeID || combo.SecondPerfumeID == perfumeID {
			matches = append(matches, combo)
		}
	}
	return matches, nil
}

func (s *ComboStore) CountForPerfume(ctx context.Context, userID, perfumeID int64) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM combos WHERE user_id = ? AND (first_perfume_id = ? OR second_perfume_id = ?)`,
		userID, perfumeID, perfumeID).Scan(&count)
	return count, err
}

func (s *ComboStore) Delete(ctx context.Context, userID, comboID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM combos WHERE id = ? AND user_id = ?`, comboID, userID)
	if err != nil {
		return err
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *ComboStore) checkBothOwned(ctx context.Context, userID, firstID, secondID int64) error {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM perfumes WHERE user_id = ? AND id IN (?, ?)`,
		userID, firstID, secondID).Scan(&count)
	if err != nil {
		return err
	}
	if count != 2 {
		return ErrNotFound
	}
	return nil
}

func (s *ComboStore) tags(ctx context.Context, comboID int64) ([]perfume.Tag, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT kind, value FROM combo_tags WHERE combo_id = ? ORDER BY kind, value`, comboID)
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

func (s *ComboStore) allTags(ctx context.Context, userID int64) (map[int64][]perfume.Tag, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT ct.combo_id, ct.kind, ct.value
		FROM combo_tags ct
		JOIN combos c ON c.id = ct.combo_id
		WHERE c.user_id = ?
		ORDER BY ct.kind, ct.value`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	tagsByCombo := make(map[int64][]perfume.Tag)
	for rows.Next() {
		var comboID int64
		var tag perfume.Tag
		if err := rows.Scan(&comboID, &tag.Kind, &tag.Value); err != nil {
			return nil, err
		}
		tagsByCombo[comboID] = append(tagsByCombo[comboID], tag)
	}
	return tagsByCombo, rows.Err()
}

func insertComboTags(ctx context.Context, tx *sql.Tx, comboID int64, tags []perfume.Tag) error {
	for _, tag := range tags {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO combo_tags (combo_id, kind, value) VALUES (?, ?, ?)`,
			comboID, tag.Kind, tag.Value); err != nil {
			return err
		}
	}
	return nil
}

func scanCombo(row scanner) (perfume.Combo, error) {
	var combo perfume.Combo
	var createdAt, updatedAt string
	err := row.Scan(&combo.ID, &combo.UserID, &combo.FirstPerfumeID, &combo.SecondPerfumeID, &combo.Rating, &combo.Note, &createdAt, &updatedAt)
	if err != nil {
		return perfume.Combo{}, fmt.Errorf("combo scannen: %w", err)
	}
	combo.CreatedAt = parseTime(createdAt)
	combo.UpdatedAt = parseTime(updatedAt)
	return combo, nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") || strings.Contains(msg, "constraint failed")
}
