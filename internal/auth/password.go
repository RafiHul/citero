package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmptyPassword   = errors.New("password tidak boleh kosong")
	ErrPasswordTooLong = errors.New("password maksimal 72 byte")

	// dummyPasswordHash dihitung satu kali saat startup agar kegagalan login (org/user tidak ditemukan)
	// tetap menjalankan verifikasi bcrypt dengan durasi sebanding (mencegah timing user enumeration).
	dummyPasswordHash []byte
)

func init() {
	h, err := bcrypt.GenerateFromPassword([]byte("citero-timing-safe-dummy-password-9988!"), bcrypt.DefaultCost)
	if err == nil {
		dummyPasswordHash = h
	}
}

// HashPassword menghasilkan hash bcrypt dari password plaintext.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}
	if len([]byte(password)) > 72 {
		return "", ErrPasswordTooLong
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// CheckPassword memverifikasi apakah password cocok dengan hash bcrypt.
func CheckPassword(password, passwordHash string) bool {
	if password == "" || passwordHash == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) == nil
}

// ConsumeDummyPasswordCheck menjalankan perbandingan bcrypt terhadap hash dummy untuk menyamakan waktu respons.
func ConsumeDummyPasswordCheck(password string) {
	if len(dummyPasswordHash) == 0 {
		return
	}
	pw := []byte(password)
	if len(pw) > 72 {
		pw = pw[:72]
	}
	_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, pw)
}
