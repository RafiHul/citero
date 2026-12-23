package httpx

import (
	"errors"
	"net/mail"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

// ValidationFault menampung daftar pesan error validasi per field (HTTP 422).
type ValidationFault struct {
	Fields map[string]string
}

func (v *ValidationFault) Error() string {
	return "validasi input gagal"
}

func NewValidationFault(fields map[string]string) *ValidationFault {
	return &ValidationFault{Fields: fields}
}

func SingleFieldFault(field, message string) *ValidationFault {
	return &ValidationFault{
		Fields: map[string]string{field: message},
	}
}

func IsValidEmail(email string) bool {
	if email == "" || len(email) > 255 {
		return false
	}
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email && strings.Contains(email, "@")
}

func ParseUniqueUUIDs(raw []string) ([]uuid.UUID, error) {
	seen := make(map[uuid.UUID]struct{}, len(raw))
	out := make([]uuid.UUID, 0, len(raw))
	for _, s := range raw {
		id, err := uuid.Parse(strings.TrimSpace(s))
		if err != nil || id == uuid.Nil {
			return nil, errors.New("invalid uuid")
		}
		if _, exists := seen[id]; !exists {
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out, nil
}

func NormalizePagination(page, limit int) (cleanPage int, cleanLimit int, offset int) {
	cleanPage = page
	if cleanPage < 1 {
		cleanPage = 1
	}
	cleanLimit = limit
	if cleanLimit < 1 {
		cleanLimit = 20
	}
	if cleanLimit > 100 {
		cleanLimit = 100
	}
	offset = (cleanPage - 1) * cleanLimit
	return cleanPage, cleanLimit, offset
}

// ValidatePasswordStrength memvalidasi kekuatan password pengguna:
// minimal 10 karakter, maksimal 72 byte (batas bcrypt), serta wajib memuat huruf dan angka/simbol.
func ValidatePasswordStrength(password string) string {
	if len([]rune(password)) < 10 || len([]byte(password)) > 72 {
		return "Password wajib 10-72 karakter"
	}

	hasLetter := false
	hasDigitOrSymbol := false
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		} else if unicode.IsNumber(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) {
			hasDigitOrSymbol = true
		}
	}

	if !hasLetter || !hasDigitOrSymbol {
		return "Password wajib mengandung kombinasi huruf dan angka atau simbol"
	}
	return ""
}
