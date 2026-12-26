package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const CurrentKeyVersion = "v1"

var (
	ErrInvalidKeyLength      = errors.New("AES-256 encryption key must be exactly 32 bytes")
	ErrEmptyPlaintext        = errors.New("plaintext cannot be empty")
	ErrInvalidCiphertext     = errors.New("invalid or corrupted ciphertext")
	ErrUnsupportedKeyVersion = errors.New("unrecognized encryption key version")
)

type Cipher struct {
	gcm cipher.AEAD
}

func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, ErrInvalidKeyLength
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize AES-GCM: %w", err)
	}

	return &Cipher{gcm: gcm}, nil
}

func (c *Cipher) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", ErrEmptyPlaintext
	}

	nonce := make([]byte, c.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate random nonce: %w", err)
	}

	sealed := c.gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return CurrentKeyVersion + ":" + base64.StdEncoding.EncodeToString(sealed), nil
}

func (c *Cipher) Decrypt(encodedCiphertext string) (string, error) {
	if encodedCiphertext == "" {
		return "", ErrInvalidCiphertext
	}

	payload := encodedCiphertext
	if idx := strings.IndexByte(encodedCiphertext, ':'); idx != -1 {
		version := encodedCiphertext[:idx]
		if version != CurrentKeyVersion {
			return "", ErrUnsupportedKeyVersion
		}
		payload = encodedCiphertext[idx+1:]
	}

	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", ErrInvalidCiphertext
	}

	nonceSize := c.gcm.NonceSize()
	if len(raw) <= nonceSize {
		return "", ErrInvalidCiphertext
	}

	nonce, ciphertext := raw[:nonceSize], raw[nonceSize:]
	plaintext, err := c.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", ErrInvalidCiphertext
	}

	return string(plaintext), nil
}
