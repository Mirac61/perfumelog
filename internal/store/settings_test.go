package store_test

import (
	"bytes"
	"context"
	"perfumelog/internal/settings"
	"perfumelog/internal/store"
	"reflect"
	"testing"
)

func TestSettingsGetDefaultsWithoutRow(t *testing.T) {
	database := openTestStore(t)
	createTestUser(t, database.DB(), 1)
	settingsStore := store.NewSettingsStore(database.DB())

	record, err := settingsStore.Get(context.Background(), 1)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	want := store.Record{UserID: 1, Theme: settings.ThemeSystem}
	if !reflect.DeepEqual(record, want) {
		t.Errorf("got %+v, want %+v", record, want)
	}
}

func TestSettingsSaveTheme(t *testing.T) {
	tests := []struct {
		name  string
		theme settings.Theme
	}{
		{name: "system", theme: settings.ThemeSystem},
		{name: "light", theme: settings.ThemeLight},
		{name: "dark", theme: settings.ThemeDark},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			database := openTestStore(t)
			createTestUser(t, database.DB(), 1)
			settingsStore := store.NewSettingsStore(database.DB())
			ctx := context.Background()

			if err := settingsStore.SaveTheme(ctx, 1, test.theme); err != nil {
				t.Fatalf("SaveTheme: %v", err)
			}
			record, err := settingsStore.Get(ctx, 1)
			if err != nil {
				t.Fatalf("Get: %v", err)
			}
			if record.Theme != test.theme {
				t.Errorf("got theme %q, want %q", record.Theme, test.theme)
			}
		})
	}
}

func TestSettingsSaveThemeRejectsInvalidTheme(t *testing.T) {
	database := openTestStore(t)
	createTestUser(t, database.DB(), 1)
	settingsStore := store.NewSettingsStore(database.DB())
	ctx := context.Background()

	if err := settingsStore.SaveTheme(ctx, 1, settings.ThemeLight); err != nil {
		t.Fatalf("SaveTheme: %v", err)
	}
	if err := settingsStore.SaveTheme(ctx, 1, "sepia"); err == nil {
		t.Fatal("got nil error, want invalid theme error")
	}
	record, err := settingsStore.Get(ctx, 1)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if record.Theme != settings.ThemeLight {
		t.Errorf("got theme %q, want %q", record.Theme, settings.ThemeLight)
	}
}

func TestSettingsSaveThemePreservesAPIKey(t *testing.T) {
	database := openTestStore(t)
	createTestUser(t, database.DB(), 1)
	settingsStore := store.NewSettingsStore(database.DB())
	ctx := context.Background()
	ciphertext := []byte{1, 2, 3, 4}

	if err := settingsStore.SaveFragellaAPIKey(ctx, 1, ciphertext); err != nil {
		t.Fatalf("SaveFragellaAPIKey: %v", err)
	}
	if err := settingsStore.SaveTheme(ctx, 1, settings.ThemeDark); err != nil {
		t.Fatalf("SaveTheme: %v", err)
	}
	record, err := settingsStore.Get(ctx, 1)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !bytes.Equal(record.FragellaAPIKey, ciphertext) {
		t.Errorf("got key %v, want %v", record.FragellaAPIKey, ciphertext)
	}
	if record.Theme != settings.ThemeDark {
		t.Errorf("got theme %q, want %q", record.Theme, settings.ThemeDark)
	}
}

func TestSettingsSaveAPIKeyPreservesTheme(t *testing.T) {
	database := openTestStore(t)
	createTestUser(t, database.DB(), 1)
	settingsStore := store.NewSettingsStore(database.DB())
	ctx := context.Background()
	ciphertext := []byte{5, 6, 7, 8}

	if err := settingsStore.SaveTheme(ctx, 1, settings.ThemeLight); err != nil {
		t.Fatalf("SaveTheme: %v", err)
	}
	if err := settingsStore.SaveFragellaAPIKey(ctx, 1, ciphertext); err != nil {
		t.Fatalf("SaveFragellaAPIKey: %v", err)
	}
	record, err := settingsStore.Get(ctx, 1)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if record.Theme != settings.ThemeLight {
		t.Errorf("got theme %q, want %q", record.Theme, settings.ThemeLight)
	}
	if !bytes.Equal(record.FragellaAPIKey, ciphertext) {
		t.Errorf("got key %v, want %v", record.FragellaAPIKey, ciphertext)
	}
}

func TestSettingsSaveAPIKeyRejectsEmptyCiphertext(t *testing.T) {
	tests := []struct {
		name       string
		ciphertext []byte
	}{
		{name: "nil", ciphertext: nil},
		{name: "empty", ciphertext: []byte{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			database := openTestStore(t)
			createTestUser(t, database.DB(), 1)
			settingsStore := store.NewSettingsStore(database.DB())

			if err := settingsStore.SaveFragellaAPIKey(context.Background(), 1, test.ciphertext); err == nil {
				t.Fatal("got nil error, want empty ciphertext error")
			}
		})
	}
}

func TestSettingsDeleteAPIKey(t *testing.T) {
	database := openTestStore(t)
	createTestUser(t, database.DB(), 1)
	settingsStore := store.NewSettingsStore(database.DB())
	ctx := context.Background()

	if err := settingsStore.SaveTheme(ctx, 1, settings.ThemeDark); err != nil {
		t.Fatalf("SaveTheme: %v", err)
	}
	if err := settingsStore.SaveFragellaAPIKey(ctx, 1, []byte{9, 10, 11}); err != nil {
		t.Fatalf("SaveFragellaAPIKey: %v", err)
	}
	if err := settingsStore.DeleteFragellaAPIKey(ctx, 1); err != nil {
		t.Fatalf("DeleteFragellaAPIKey: %v", err)
	}
	record, err := settingsStore.Get(ctx, 1)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if record.FragellaAPIKey != nil {
		t.Errorf("got key %v, want nil", record.FragellaAPIKey)
	}
	if record.Theme != settings.ThemeDark {
		t.Errorf("got theme %q, want %q", record.Theme, settings.ThemeDark)
	}
}

func TestSettingsAreSeparatedByAccount(t *testing.T) {
	database := openTestStore(t)
	createTestUser(t, database.DB(), 1)
	createTestUser(t, database.DB(), 2)
	settingsStore := store.NewSettingsStore(database.DB())
	ctx := context.Background()
	firstKey := []byte{1, 1, 1}
	secondKey := []byte{2, 2, 2}

	if err := settingsStore.SaveTheme(ctx, 1, settings.ThemeDark); err != nil {
		t.Fatalf("save first theme: %v", err)
	}
	if err := settingsStore.SaveFragellaAPIKey(ctx, 1, firstKey); err != nil {
		t.Fatalf("save first key: %v", err)
	}
	if err := settingsStore.SaveTheme(ctx, 2, settings.ThemeLight); err != nil {
		t.Fatalf("save second theme: %v", err)
	}
	if err := settingsStore.SaveFragellaAPIKey(ctx, 2, secondKey); err != nil {
		t.Fatalf("save second key: %v", err)
	}

	first, err := settingsStore.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get first settings: %v", err)
	}
	second, err := settingsStore.Get(ctx, 2)
	if err != nil {
		t.Fatalf("get second settings: %v", err)
	}
	if first.Theme != settings.ThemeDark || !bytes.Equal(first.FragellaAPIKey, firstKey) {
		t.Errorf("got first settings %+v, want dark theme and first key", first)
	}
	if second.Theme != settings.ThemeLight || !bytes.Equal(second.FragellaAPIKey, secondKey) {
		t.Errorf("got second settings %+v, want light theme and second key", second)
	}
}

func TestSettingsCascadeOnUserDelete(t *testing.T) {
	database := openTestStore(t)
	createTestUser(t, database.DB(), 1)
	settingsStore := store.NewSettingsStore(database.DB())
	ctx := context.Background()

	if err := settingsStore.SaveTheme(ctx, 1, settings.ThemeDark); err != nil {
		t.Fatalf("SaveTheme: %v", err)
	}
	if _, err := database.DB().ExecContext(ctx, `DELETE FROM users WHERE id = 1`); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	var count int
	if err := database.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM user_settings WHERE user_id = 1`).Scan(&count); err != nil {
		t.Fatalf("count settings: %v", err)
	}
	if count != 0 {
		t.Errorf("got %d settings rows, want 0", count)
	}
}

func TestSettingsAll(t *testing.T) {
	database := openTestStore(t)
	createTestUser(t, database.DB(), 1)
	createTestUser(t, database.DB(), 2)
	settingsStore := store.NewSettingsStore(database.DB())
	ctx := context.Background()

	records, err := settingsStore.All(ctx)
	if err != nil {
		t.Fatalf("All empty: %v", err)
	}
	if len(records) != 0 {
		t.Errorf("got %d records, want 0", len(records))
	}

	if err := settingsStore.SaveFragellaAPIKey(ctx, 1, []byte{1, 2}); err != nil {
		t.Fatalf("save first key: %v", err)
	}
	if err := settingsStore.SaveTheme(ctx, 2, settings.ThemeDark); err != nil {
		t.Fatalf("save second theme: %v", err)
	}
	if err := settingsStore.SaveFragellaAPIKey(ctx, 2, []byte{3, 4}); err != nil {
		t.Fatalf("save second key: %v", err)
	}

	records, err = settingsStore.All(ctx)
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	want := []store.Record{
		{UserID: 1, Theme: settings.ThemeSystem, FragellaAPIKey: []byte{1, 2}},
		{UserID: 2, Theme: settings.ThemeDark, FragellaAPIKey: []byte{3, 4}},
	}
	if !reflect.DeepEqual(records, want) {
		t.Errorf("got %+v, want %+v", records, want)
	}
}

func TestSettingsGetRejectsInvalidStoredTheme(t *testing.T) {
	database := openTestStore(t)
	createTestUser(t, database.DB(), 1)
	database.DB().SetMaxOpenConns(1)
	ctx := context.Background()

	if _, err := database.DB().ExecContext(ctx, `PRAGMA ignore_check_constraints = ON`); err != nil {
		t.Fatalf("ignore checks: %v", err)
	}
	if _, err := database.DB().ExecContext(ctx,
		`INSERT INTO user_settings (user_id, theme) VALUES (1, 'sepia')`); err != nil {
		t.Fatalf("insert invalid theme: %v", err)
	}
	if _, err := database.DB().ExecContext(ctx, `PRAGMA ignore_check_constraints = OFF`); err != nil {
		t.Fatalf("enable checks: %v", err)
	}

	settingsStore := store.NewSettingsStore(database.DB())
	if _, err := settingsStore.Get(ctx, 1); err == nil {
		t.Fatal("got nil error, want invalid stored theme error")
	}
}
