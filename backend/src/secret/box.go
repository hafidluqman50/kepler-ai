package secret

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "crypto/sha256"
    "errors"
    "fmt"
)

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

func (box *Box) Seal(plain string) ([]byte, error) {
    nonce := make([]byte, box.aead.NonceSize())
    if _, err := rand.Read(nonce); err != nil {
        return nil, fmt.Errorf("nonce: %w", err)
    }

    return box.aead.Seal(nonce, nonce, []byte(plain), nil), nil
}

func (box *Box) Open(sealed []byte) (string, error) {
    nonceSize := box.aead.NonceSize()
    if len(sealed) < nonceSize {
        return "", errors.New("sealed value too short")
    }

    plain, err := box.aead.Open(nil, sealed[:nonceSize], sealed[nonceSize:], nil)
    if err != nil {
        return "", errors.New("cannot decrypt value (was ENCRYPTION_KEY changed?)")
    }

    return string(plain), nil
}
