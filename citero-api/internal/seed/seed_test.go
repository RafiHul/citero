package seed

import (
	"testing"
)

func TestValidateOptionsDefaultsAndErrors(t *testing.T) {
	defaults := OptionsFromEnv()
	clean, err := ValidateOptions(defaults)
	if err != nil {
		t.Fatalf("expected default seed options to be valid, got: %v", err)
	}
	if clean.OrgSlug != "citero-demo" {
		t.Fatalf("expected default slug citero-demo, got %q", clean.OrgSlug)
	}
	if clean.AdminEmail != "admin@citero.local" {
		t.Fatalf("expected default email admin@citero.local, got %q", clean.AdminEmail)
	}

	badSlug := defaults
	badSlug.OrgSlug = "Invalid Slug!"
	if _, err := ValidateOptions(badSlug); err == nil {
		t.Fatal("expected invalid slug to fail validation")
	}

	weakPassword := defaults
	weakPassword.AdminPassword = "short"
	if _, err := ValidateOptions(weakPassword); err == nil {
		t.Fatal("expected weak password to fail validation")
	}

	badEmail := defaults
	badEmail.AdminEmail = "not-an-email"
	if _, err := ValidateOptions(badEmail); err == nil {
		t.Fatal("expected invalid email to fail validation")
	}
}
