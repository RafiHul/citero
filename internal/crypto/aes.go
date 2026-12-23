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
	ErrInvalidKeyLength      = errors.New("kunci enkripsi AES-256 harus tepat 32 byte")
	ErrEmptyPlaintext        = errors.New("plaintext tidak boleh kosong")
	ErrInvalidCiphertext     = errors.New("ciphertext tidak valid atau rusak")
	ErrUnsupportedKeyVersion = errors.New("versi kunci enkripsi tidak dikenali")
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

// Encrypt mengenkripsi plaintext dengan nonce acak baru dan menyertakan prefix versi kunci "v1:<base64>"
// agar mendukung rotasi kunci di masa depan.
func (c *Cipher) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", ErrEmptyPlaintext
	}

	nonce := make([]byte, c.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("gagal membuat nonce acak: %w", err)
	}

	sealed := c.gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return CurrentKeyVersion + ":" + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt mendekripsi ciphertext berprefix "v1:" (serta tetap kompatibel dengan format lama tanpa prefix).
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
