package store

import (
	"context"
	"fmt"
	"os"
)

// Backup schreibt eine in sich konsistente Kopie der Datenbank nach target
// (VACUUM INTO, geht im laufenden Betrieb). Erst in eine Zwischendatei, damit
// ein Abbruch keine alte Sicherung zerstört.
func (s *Store) Backup(ctx context.Context, target string) error {
	temp := target + ".tmp"
	if err := os.Remove(temp); err != nil && !os.IsNotExist(err) {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, temp); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	return os.Rename(temp, target)
}
