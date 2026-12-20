// Package secret encrypts small values at rest (users' LLM API keys).
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
)

// Box seals and opens values with AES-256-GCM. The 32-byte key is derived
// from a passphrase with SHA-256, so any long random string works.
// Changing the passphrase makes every stored value unreadable.
type Box struct{ aead cipher.AEAD }

func NewBox(passphrase string) (*Box, error) {
	if len(passphrase) < 16 {
		return nil, errors.New("encryption passphrase must be at least 16 characters")
	}
	key := sha256.Sum256([]byte("keplerai/secret-box/v1:" + passphrase))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// Seal returns nonce || ciphertext.
func (b *Box) Seal(plain string) ([]byte, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("nonce: %w", err)
	}
	return b.aead.Seal(nonce, nonce, []byte(plain), nil), nil
}

func (b *Box) Open(sealed []byte) (string, error) {
	n := b.aead.NonceSize()
	if len(sealed) < n {
		return "", errors.New("sealed value too short")
	}
	plain, err := b.aead.Open(nil, sealed[:n], sealed[n:], nil)
	if err != nil {
		return "", errors.New("cannot decrypt value (was ENCRYPTION_KEY changed?)")
	}
	return string(plain), nil
}
