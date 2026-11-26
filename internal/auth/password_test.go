package auth_test

import (
	"context"
	"errors"
	"perfumelog/internal/auth"
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	hasher := auth.NewHasher()
	ctx := context.Background()

	encoded, err := hasher.Hash(ctx, "ein langes passwort")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$") {
		t.Fatalf("Hash = %q, want Präfix $argon2id$", encoded)
	}

	tests := []struct {
		name     string
		hash     string
		password string
		wantErr  error
	}{
		{"richtig", encoded, "ein langes passwort", nil},
		{"falsch", encoded, "falsches passwort", auth.ErrPasswordMismatch},
		{"ungültiger hash", "kein-phc-format", "irgendwas", auth.ErrInvalidHash},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got := hasher.Verify(ctx, testCase.hash, testCase.password)
			if testCase.wantErr == nil {
				if got != nil {
					t.Fatalf("Verify = %v, want nil", got)
				}
				return
			}
			if !errors.Is(got, testCase.wantErr) {
				t.Fatalf("Verify = %v, want %v", got, testCase.wantErr)
			}
		})
	}
}
