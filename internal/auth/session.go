package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"
)

// SessionTTL: Sitzungen halten 30 Tage.
const SessionTTL = 30 * 24 * time.Hour

type Session struct {
	TokenHash []byte
	UserID    int64
	CreatedAt time.Time
	ExpiresAt time.Time
}

// newSessionToken erzeugt ein zufälliges Token (32 Bytes) und dessen
// SHA-256-Hash. Nur der Hash kommt in die Datenbank.
func newSessionToken() (token string, hash []byte, err error) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(random)
	return token, tokenHash(token), nil
}

func tokenHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
