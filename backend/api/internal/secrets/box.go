// Package secrets encrypts integration secrets at rest (AES-256-GCM).
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
)

var (
	ErrNotConfigured = errors.New("secrets: INTEGRATIONS_MASTER_KEY not configured")
	ErrDecrypt       = errors.New("secrets: decrypt failed (wrong master key or corrupted data)")
	errBadKey        = errors.New("secrets: INTEGRATIONS_MASTER_KEY must be base64 of exactly 32 bytes")
)

type Box struct{ aead cipher.AEAD }

// NewBox parses a std-base64 32-byte master key. Empty input returns ErrNotConfigured.
func NewBox(masterB64 string) (*Box, error) {
	if masterB64 == "" {
		return nil, ErrNotConfigured
	}
	k, err := base64.StdEncoding.DecodeString(masterB64)
	if err != nil || len(k) != 32 {
		return nil, errBadKey
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// Seal encrypts plaintext. aad binds the ciphertext to its row (e.g. "llm_key:<id>") so rows cannot be swapped.
func (b *Box) Seal(plaintext, aad []byte) ([]byte, []byte, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return b.aead.Seal(nil, nonce, plaintext, aad), nonce, nil
}

func (b *Box) Open(ciphertext, nonce, aad []byte) ([]byte, error) {
	if len(nonce) != b.aead.NonceSize() {
		return nil, ErrDecrypt
	}
	pt, err := b.aead.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	return pt, nil
}
