package web

import (
	"errors"
	"fmt"
	"net"
	"os"
	"perfumelog/internal/settings"
	"strconv"
	"strings"
)

// Config hält die Einstellungen aus Umgebungsvariablen (docs/architektur.md).
type Config struct {
	ListenAddr   string
	DataDir      string
	AllowedHosts []string
	CookieSecure bool
	SetupToken   string
	DevNoLogin   bool

	FragellaAPIKey string // optional
	SettingsCipher *settings.Cipher
}

func LoadConfig() (Config, error) {
	cfg := Config{ListenAddr: "127.0.0.1:8090"}

	if addr := strings.TrimSpace(os.Getenv("LISTEN_ADDR")); addr != "" {
		cfg.ListenAddr = addr
	}

	cfg.AllowedHosts = splitComma(os.Getenv("ALLOWED_HOSTS"))
	cfg.DataDir = strings.TrimSpace(os.Getenv("DATA_DIR"))
	if err := applyDefaults(&cfg); err != nil {
		return Config{}, err
	}

	cfg.SetupToken = os.Getenv("SETUP_TOKEN")
	if cfg.SetupToken == "" {
		return Config{}, errors.New("SETUP_TOKEN fehlt: Token für die erste Registrierung")
	}

	cfg.FragellaAPIKey = strings.TrimSpace(os.Getenv("FRAGELLA_API_KEY"))
	encryptionKey := strings.TrimSpace(os.Getenv("SETTINGS_ENCRYPTION_KEY"))
	if encryptionKey != "" {
		cipher, err := settings.NewCipher(encryptionKey)
		if err != nil {
			return Config{}, fmt.Errorf("SETTINGS_ENCRYPTION_KEY: %w", err)
		}
		cfg.SettingsCipher = cipher
	}
	cfg.CookieSecure = parseBool(os.Getenv("COOKIE_SECURE"))

	cfg.DevNoLogin = parseBool(os.Getenv("DEV_NO_LOGIN"))
	if cfg.DevNoLogin && !isLoopback(cfg.ListenAddr) {
		return Config{}, errors.New("DEV_NO_LOGIN geht nur, wenn LISTEN_ADDR eine Loopback-Adresse ist, z. B. 127.0.0.1:8090")
	}
	return cfg, nil
}

func applyDefaults(cfg *Config) error {
	if !isLoopback(cfg.ListenAddr) {
		return requireOpenAddressDefaults(cfg)
	}
	if len(cfg.AllowedHosts) == 0 {
		cfg.AllowedHosts = []string{"localhost", "127.0.0.1"}
	}
	if cfg.DataDir == "" {
		cfg.DataDir = "./data"
	}
	return nil
}

func requireOpenAddressDefaults(cfg *Config) error {
	if len(cfg.AllowedHosts) == 0 {
		return errors.New("ALLOWED_HOSTS fehlt: eine kommaseparierte Liste erlaubter Hosts, z. B. localhost")
	}
	if cfg.DataDir == "" {
		return errors.New("DATA_DIR fehlt: Ordner für Datenbank und Fotos")
	}
	return nil
}

func isLoopback(listenAddr string) bool {
	host, _, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func parseBool(value string) bool {
	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return false
	}
	return parsed
}

func splitComma(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
