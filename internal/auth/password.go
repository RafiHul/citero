package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmptyPassword   = errors.New("password cannot be empty")
	ErrPasswordTooLong = errors.New("password must not exceed 72 bytes")

	dummyPasswordHash []byte
)

func init() {
	h, err := bcrypt.GenerateFromPassword([]byte("citero-timing-safe-dummy-password-9988!"), bcrypt.DefaultCost)
	if err == nil {
		dummyPasswordHash = h
	}
}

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

func CheckPassword(password, passwordHash string) bool {
	if password == "" || passwordHash == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) == nil
}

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
