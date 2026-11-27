package settings_test

import (
	"bytes"
	"encoding/base64"
	"perfumelog/internal/settings"
	"strings"
	"testing"
)

func newTestCipher(t *testing.T, key byte) *settings.Cipher {
	t.Helper()
	encodedKey := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{key}, 32))
	cipher, err := settings.NewCipher(encodedKey)
	if err != nil {
		t.Fatalf("NewCipher: %v", err)
	}
	return cipher
}

func TestCipherRoundtrip(t *testing.T) {
	cipher := newTestCipher(t, 1)
	tests := []struct {
		name      string
		plaintext string
	}{
		{name: "empty", plaintext: ""},
		{name: "text", plaintext: "test-api-key"},
		{name: "unicode", plaintext: "Schlüssel-ße-🔐"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ciphertext, err := cipher.Encrypt(test.plaintext)
			if err != nil {
				t.Fatalf("Encrypt: %v", err)
			}
			got, err := cipher.Decrypt(ciphertext)
			if err != nil {
				t.Fatalf("Decrypt: %v", err)
			}
			if got != test.plaintext {
				t.Errorf("got %q, want %q", got, test.plaintext)
			}
		})
	}
}

func TestCipherUsesUniqueNonces(t *testing.T) {
	cipher := newTestCipher(t, 2)
	first, err := cipher.Encrypt("repeated-test-value")
	if err != nil {
		t.Fatalf("first Encrypt: %v", err)
	}
	second, err := cipher.Encrypt("repeated-test-value")
	if err != nil {
		t.Fatalf("second Encrypt: %v", err)
	}
	if bytes.Equal(first, second) {
		t.Fatal("got identical ciphertexts, want unique ciphertexts")
	}
}

func TestCipherRejectsInvalidCiphertext(t *testing.T) {
	cipher := newTestCipher(t, 3)
	const plaintext = "sensitive-test-plaintext"
	ciphertext, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	modifiedNonce := bytes.Clone(ciphertext)
	modifiedNonce[0] ^= 1
	modifiedCiphertext := bytes.Clone(ciphertext)
	modifiedCiphertext[len(modifiedCiphertext)-1] ^= 1

	tests := []struct {
		name       string
		ciphertext []byte
	}{
		{name: "nil", ciphertext: nil},
		{name: "short nonce", ciphertext: make([]byte, 11)},
		{name: "missing authentication tag", ciphertext: make([]byte, 12)},
		{name: "truncated", ciphertext: bytes.Clone(ciphertext[:len(ciphertext)-1])},
		{name: "modified nonce", ciphertext: modifiedNonce},
		{name: "modified ciphertext", ciphertext: modifiedCiphertext},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := cipher.Decrypt(test.ciphertext)
			if err == nil {
				t.Fatal("got nil error, want decryption error")
			}
			if got != "" {
				t.Errorf("got plaintext %q, want empty", got)
			}
			if strings.Contains(err.Error(), plaintext) {
				t.Errorf("error contains plaintext: %v", err)
			}
		})
	}
}

func TestCipherRejectsWrongKey(t *testing.T) {
	const plaintext = "wrong-key-test-plaintext"
	ciphertext, err := newTestCipher(t, 4).Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	got, err := newTestCipher(t, 5).Decrypt(ciphertext)
	if err == nil {
		t.Fatal("got nil error, want decryption error")
	}
	if got != "" {
		t.Errorf("got plaintext %q, want empty", got)
	}
	if strings.Contains(err.Error(), plaintext) {
		t.Errorf("error contains plaintext: %v", err)
	}
}

func TestNewCipherValidatesKey(t *testing.T) {
	tests := []struct {
		name       string
		encodedKey string
	}{
		{name: "invalid base64", encodedKey: "not-base64%%"},
		{name: "empty key", encodedKey: ""},
		{name: "31 bytes", encodedKey: base64.StdEncoding.EncodeToString(make([]byte, 31))},
		{name: "33 bytes", encodedKey: base64.StdEncoding.EncodeToString(make([]byte, 33))},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := settings.NewCipher(test.encodedKey); err == nil {
				t.Fatal("got nil error, want invalid key error")
			}
		})
	}
}
