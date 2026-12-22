package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

var (
	ErrInvalidKeyLength  = errors.New("kunci enkripsi AES-256 harus tepat 32 byte")
	ErrEmptyPlaintext    = errors.New("plaintext tidak boleh kosong")
	ErrInvalidCiphertext = errors.New("ciphertext tidak valid atau rusak")
)

type Cipher struct {
	gcm cipher.AEAD
}

// NewCipher membuat instance AES-256-GCM dari kunci 32 byte.
func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, ErrInvalidKeyLength
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("gagal inisialisasi aes cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gagal inisialisasi aes-gcm: %w", err)
	}

	return &Cipher{gcm: gcm}, nil
}

// Encrypt mengenkripsi plaintext dengan nonce acak baru dan mengembalikan string base64 (nonce || ciphertext).
func (c *Cipher) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", ErrEmptyPlaintext
	}

	nonce := make([]byte, c.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("gagal membuat nonce acak: %w", err)
	}

	sealed := c.gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt mendekripsi string base64 hasil Encrypt kembali menjadi plaintext.
func (c *Cipher) Decrypt(encodedCiphertext string) (string, error) {
	if encodedCiphertext == "" {
		return "", ErrInvalidCiphertext
	}

	raw, err := base64.StdEncoding.DecodeString(encodedCiphertext)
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
