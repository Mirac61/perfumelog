package web

import (
	"encoding/base64"
	"strings"
	"testing"
)

type configCase struct {
	name       string
	env        map[string]string
	wantErr    string
	wantListen string
	wantData   string
	wantHosts  string
}

func TestLoadConfig(t *testing.T) {
	cases := []configCase{
		{
			name:       "loopback gets local defaults",
			env:        map[string]string{"SETUP_TOKEN": "token"},
			wantListen: "127.0.0.1:8090",
			wantData:   "./data",
			wantHosts:  "localhost,127.0.0.1",
		},
		{
			name: "explicit loopback values stay",
			env: map[string]string{
				"SETUP_TOKEN":   "token",
				"LISTEN_ADDR":   "127.0.0.1:9000",
				"ALLOWED_HOSTS": "example.test",
				"DATA_DIR":      "/tmp/data",
			},
			wantListen: "127.0.0.1:9000",
			wantData:   "/tmp/data",
			wantHosts:  "example.test",
		},
		{
			name: "open address needs allowed hosts",
			env: map[string]string{
				"SETUP_TOKEN": "token",
				"LISTEN_ADDR": ":8090",
				"DATA_DIR":    "./data",
			},
			wantErr: "ALLOWED_HOSTS",
		},
		{
			name: "open address needs data dir",
			env: map[string]string{
				"SETUP_TOKEN":   "token",
				"LISTEN_ADDR":   ":8090",
				"ALLOWED_HOSTS": "example.test",
			},
			wantErr: "DATA_DIR",
		},
		{
			name: "open address with both is allowed",
			env: map[string]string{
				"SETUP_TOKEN":   "token",
				"LISTEN_ADDR":   ":8090",
				"ALLOWED_HOSTS": "example.test",
				"DATA_DIR":      "./data",
			},
			wantListen: ":8090",
			wantData:   "./data",
			wantHosts:  "example.test",
		},
		{
			name:    "setup token always required",
			env:     map[string]string{},
			wantErr: "SETUP_TOKEN",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			setConfigEnv(t, testCase.env)

			config, err := LoadConfig()
			assertConfig(t, config, err, testCase)
		})
	}
}

func TestSettingsEncryptionKeyConfig(t *testing.T) {
	validKey := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	cases := []struct {
		name       string
		key        string
		wantErr    bool
		wantCipher bool
	}{
		{name: "missing is allowed until a key is saved"},
		{name: "valid base64 key", key: validKey, wantCipher: true},
		{name: "invalid base64", key: "not-base64", wantErr: true},
		{name: "wrong length", key: base64.StdEncoding.EncodeToString([]byte("too short")), wantErr: true},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			setConfigEnv(t, map[string]string{"SETUP_TOKEN": "token", "SETTINGS_ENCRYPTION_KEY": testCase.key})
			config, err := LoadConfig()
			if testCase.wantErr {
				if err == nil || !strings.Contains(err.Error(), "SETTINGS_ENCRYPTION_KEY") {
					t.Fatalf("got error %v, want encryption key error", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("load config: %v", err)
			}
			if (config.SettingsCipher != nil) != testCase.wantCipher {
				t.Errorf("got cipher %t, want %t", config.SettingsCipher != nil, testCase.wantCipher)
			}
		})
	}
}

func setConfigEnv(t *testing.T, values map[string]string) {
	t.Helper()

	for _, key := range []string{"LISTEN_ADDR", "ALLOWED_HOSTS", "DATA_DIR", "SETUP_TOKEN", "COOKIE_SECURE", "FRAGELLA_API_KEY", "SETTINGS_ENCRYPTION_KEY", "DEV_NO_LOGIN"} {
		t.Setenv(key, "")
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func assertConfig(t *testing.T, config Config, err error, testCase configCase) {
	t.Helper()

	if testCase.wantErr != "" {
		if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
			t.Fatalf("got error %v, want it to contain %q", err, testCase.wantErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if config.ListenAddr != testCase.wantListen {
		t.Errorf("got listen address %q, want %q", config.ListenAddr, testCase.wantListen)
	}
	if config.DataDir != testCase.wantData {
		t.Errorf("got data dir %q, want %q", config.DataDir, testCase.wantData)
	}
	if got := strings.Join(config.AllowedHosts, ","); got != testCase.wantHosts {
		t.Errorf("got allowed hosts %q, want %q", got, testCase.wantHosts)
	}
}
