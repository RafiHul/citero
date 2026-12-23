package httpx

import (
	"testing"

	"github.com/google/uuid"
)

func TestValidatorHelpers(t *testing.T) {
	if !IsValidEmail("siti@kliniksehat.id") {
		t.Fatal("expected valid email")
	}
	if IsValidEmail("not-an-email") || IsValidEmail("Budi <budi@klinik.id>") {
		t.Fatal("expected display-name or malformed email to be rejected")
	}

	id1 := uuid.New()
	id2 := uuid.New()
	ids, err := ParseUniqueUUIDs([]string{id1.String(), id2.String(), id1.String()})
	if err != nil {
		t.Fatalf("expected valid UUIDs, got %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("expected deduplicated slice of 2 UUIDs, got %d", len(ids))
	}

	if _, err := ParseUniqueUUIDs([]string{"invalid-uuid"}); err == nil {
		t.Fatal("expected error on invalid uuid")
	}

	page, limit, offset := NormalizePagination(0, 500)
	if page != 1 || limit != 100 || offset != 0 {
		t.Fatalf("unexpected normalized pagination: page=%d limit=%d offset=%d", page, limit, offset)
	}

	if msg := ValidatePasswordStrength("Short1!"); msg == "" {
		t.Fatal("expected <10 char password to be rejected")
	}
	if msg := ValidatePasswordStrength("onlyletterswithoutdigits"); msg == "" {
		t.Fatal("expected letters-only password to be rejected")
	}
	if msg := ValidatePasswordStrength("StrongPass123!"); msg != "" {
		t.Fatalf("expected strong password to pass, got %q", msg)
	}
}
