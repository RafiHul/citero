package crypto

import (
	"strings"
	"testing"
)

func TestAESGCMRoundTripAndSecurity(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	c, err := NewCipher(key)
	if err != nil {
		t.Fatalf("expected valid cipher, got error: %v", err)
	}

	secret := "sk-or-v1-9f8e7d6c5b4a3210fedcba9876543210"
	enc1, err := c.Encrypt(secret)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	enc2, err := c.Encrypt(secret)
	if err != nil {
		t.Fatalf("second encrypt failed: %v", err)
	}

	if enc1 == enc2 {
		t.Fatal("expected random nonce to produce distinct ciphertexts for identical plaintexts")
	}
	if !strings.HasPrefix(enc1, "v1:") {
		t.Fatalf("expected v1: version prefix on ciphertext, got %q", enc1)
	}

	// Legacy ciphertext tanpa prefix "v1:" tetap bisa didekripsi (backward compatibility)
	legacyRaw := strings.TrimPrefix(enc1, "v1:")
	if decLegacy, err := c.Decrypt(legacyRaw); err != nil || decLegacy != secret {
		t.Fatalf("expected legacy unprefixed ciphertext to decrypt cleanly, got %q err=%v", decLegacy, err)
	}

	// Unknown version prefix wajib ditolak dengan ErrUnsupportedKeyVersion
	if _, err := c.Decrypt("v99:" + legacyRaw); err != ErrUnsupportedKeyVersion {
		t.Fatalf("expected ErrUnsupportedKeyVersion, got %v", err)
	}

	dec, err := c.Decrypt(enc1)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if dec != secret {
		t.Fatalf("expected %q, got %q", secret, dec)
	}

	// Wrong key must fail
	otherCipher, _ := NewCipher([]byte("fedcba9876543210fedcba9876543210"))
	if _, err := otherCipher.Decrypt(enc1); err == nil {
		t.Fatal("expected decryption with wrong key to fail")
	}

	// Tampered ciphertext must fail
	tampered := enc1[:len(enc1)-4] + "AAAA"
	if tampered != enc1 {
		if _, err := c.Decrypt(tampered); err == nil {
			t.Fatal("expected tampered ciphertext to fail authentication")
		}
	}
}

func TestInvalidCipherKeyLength(t *testing.T) {
	if _, err := NewCipher([]byte("short-key")); err != ErrInvalidKeyLength {
		t.Fatalf("expected ErrInvalidKeyLength, got %v", err)
	}
}

func TestMaskAPIKey(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"   ", ""},
		{"short", "••••••••"},
		{"12345678", "••••••••"},
		{"123456789012", "123••••012"},
		{"sk-or-v1-abcdef1234", "sk-or-••••1234"},
	}

	for _, tc := range cases {
		got := MaskAPIKey(tc.input)
		if got != tc.want {
			t.Errorf("MaskAPIKey(%q) = %q, want %q", tc.input, got, tc.want)
		}
		if len(strings.TrimSpace(tc.input)) > 0 && got == strings.TrimSpace(tc.input) {
			t.Errorf("MaskAPIKey(%q) leaked raw input!", tc.input)
		}
	}
}
