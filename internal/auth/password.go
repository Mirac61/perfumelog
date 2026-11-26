package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parameter aus docs/architektur.md (OWASP-Empfehlung).
const (
	argonMemory      uint32 = 19 * 1024 // KiB
	argonTime        uint32 = 2
	argonParallelism uint8  = 1
	argonSaltLength  uint32 = 16
	argonKeyLength   uint32 = 32
)

// maxParallelHashes begrenzt gleichzeitige Argon2-Berechnungen,
// damit ein Ansturm den kleinen Pi-Speicher nicht sprengt.
const maxParallelHashes = 2

type Hasher struct {
	sem chan struct{}
}

func NewHasher() *Hasher {
	return &Hasher{sem: make(chan struct{}, maxParallelHashes)}
}

func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()
	return hashPassword(password)
}

func (h *Hasher) Verify(ctx context.Context, encodedHash, password string) error {
	if err := h.acquire(ctx); err != nil {
		return err
	}
	defer h.release()
	return verifyPassword(encodedHash, password)
}

func (h *Hasher) acquire(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case h.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *Hasher) release() { <-h.sem }

func hashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonParallelism, argonKeyLength)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

func verifyPassword(encodedHash, password string) error {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return ErrInvalidHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return ErrInvalidHash
	}

	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return ErrInvalidHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return ErrInvalidHash
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return ErrInvalidHash
	}
	if len(salt) == 0 || len(expected) == 0 {
		return ErrInvalidHash
	}

	// keyLength folgt dem gespeicherten Hash; der PHC-String begrenzt die Länge.
	computed := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(expected))) //nolint:gosec // Länge durch PHC-String begrenzt
	if subtle.ConstantTimeCompare(expected, computed) == 1 {
		return nil
	}
	return ErrPasswordMismatch
}
