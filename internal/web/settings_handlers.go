package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"perfumelog/internal/auth"
	"perfumelog/internal/settings"
	"perfumelog/ui/layouts"
	"perfumelog/ui/pages"
	"strings"
)

const (
	noticeThemeSaved = "Darstellung gespeichert."
	noticeKeySaved   = "Fragella-Schlüssel gespeichert."
	noticeKeyDeleted = "Fragella-Schlüssel gelöscht."
)

func (s *Server) loadFragellaClients() error {
	if s.config.FragellaAPIKey != "" {
		return nil
	}

	records, err := s.settings.All(context.Background())
	if err != nil {
		return err
	}
	for _, record := range records {
		if len(record.FragellaAPIKey) == 0 {
			continue
		}
		if s.config.SettingsCipher == nil {
			return errors.New("SETTINGS_ENCRYPTION_KEY fehlt: gespeicherte Fragella-Schlüssel können nicht gelesen werden")
		}

		apiKey, err := s.config.SettingsCipher.Decrypt(record.FragellaAPIKey)
		if err != nil {
			return fmt.Errorf("read Fragella key for user %d: %w", record.UserID, err)
		}
		s.lookup.setFragella(record.UserID, s.newFragellaClient(apiKey))
	}
	return nil
}

func (s *Server) loadTheme(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.UserIDFrom(r.Context())
		record, err := s.settings.Get(r.Context(), userID)
		if err != nil {
			s.internalError(w, r, err)
			return
		}

		ctx := layouts.WithTheme(r.Context(), string(record.Theme))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) settingsPage(w http.ResponseWriter, r *http.Request) {
	data, err := s.settingsData(r)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	switch r.URL.Query().Get("saved") {
	case "theme":
		data.Notice = noticeThemeSaved
	case "key":
		data.Notice = noticeKeySaved
	case "deleted":
		data.Notice = noticeKeyDeleted
	}
	renderPage(w, r, pages.Settings(data), http.StatusOK)
}

func (s *Server) settingsTheme(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	theme := settings.Theme(r.PostFormValue("theme"))
	if !theme.Valid() {
		s.renderSettingsError(w, r, "Wähle System, Hell oder Dunkel.", http.StatusUnprocessableEntity)
		return
	}

	userID, _ := auth.UserIDFrom(r.Context())
	if err := s.settings.SaveTheme(r.Context(), userID, theme); err != nil {
		s.internalError(w, r, err)
		return
	}
	http.Redirect(w, r, "/settings?saved=theme", http.StatusSeeOther)
}

func (s *Server) settingsFragellaKey(w http.ResponseWriter, r *http.Request) {
	if s.config.FragellaAPIKey != "" {
		http.Error(w, "Der Schlüssel wird über die Serverkonfiguration verwaltet.", http.StatusConflict)
		return
	}
	if err := parseForm(w, r); err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}
	if s.config.SettingsCipher == nil {
		s.renderSettingsError(w, r, "Zum Speichern muss SETTINGS_ENCRYPTION_KEY auf dem Server eingerichtet werden.", http.StatusServiceUnavailable)
		return
	}

	apiKey := strings.TrimSpace(r.PostFormValue("api_key"))
	if apiKey == "" || len(apiKey) > 512 {
		s.renderSettingsError(w, r, "Gib einen Fragella-Schlüssel mit höchstens 512 Zeichen ein.", http.StatusUnprocessableEntity)
		return
	}
	ciphertext, err := s.config.SettingsCipher.Encrypt(apiKey)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	userID, _ := auth.UserIDFrom(r.Context())
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	record, err := s.settings.Get(r.Context(), userID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if len(record.FragellaAPIKey) > 0 {
		http.Error(w, "Zum Ersetzen zuerst den vorhandenen Schlüssel löschen.", http.StatusConflict)
		return
	}
	if err := s.settings.SaveFragellaAPIKey(r.Context(), userID, ciphertext); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.lookup.setFragella(userID, s.newFragellaClient(apiKey))
	http.Redirect(w, r, "/settings?saved=key", http.StatusSeeOther)
}

func (s *Server) settingsFragellaKeyDelete(w http.ResponseWriter, r *http.Request) {
	if s.config.FragellaAPIKey != "" {
		http.Error(w, "Der Schlüssel wird über die Serverkonfiguration verwaltet.", http.StatusConflict)
		return
	}
	if err := parseForm(w, r); err != nil {
		http.Error(w, "Ungültige Eingabe.", http.StatusBadRequest)
		return
	}

	userID, _ := auth.UserIDFrom(r.Context())
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	if err := s.settings.DeleteFragellaAPIKey(r.Context(), userID); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.lookup.setFragella(userID, nil)
	http.Redirect(w, r, "/settings?saved=deleted", http.StatusSeeOther)
}

func (s *Server) settingsData(r *http.Request) (pages.SettingsData, error) {
	userID, _ := auth.UserIDFrom(r.Context())
	record, err := s.settings.Get(r.Context(), userID)
	if err != nil {
		return pages.SettingsData{}, err
	}
	return pages.SettingsData{
		Theme:              record.Theme,
		HasFragellaKey:     len(record.FragellaAPIKey) > 0,
		FragellaFromServer: s.config.FragellaAPIKey != "",
		EncryptionReady:    s.config.SettingsCipher != nil,
	}, nil
}

func (s *Server) renderSettingsError(w http.ResponseWriter, r *http.Request, message string, status int) {
	data, err := s.settingsData(r)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	data.Error = message
	renderPage(w, r, pages.Settings(data), status)
}
