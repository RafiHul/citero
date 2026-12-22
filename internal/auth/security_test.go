package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestPasswordHashAndCheck(t *testing.T) {
	hash, err := HashPassword("StrongPassword123!")
	if err != nil {
		t.Fatalf("expected no error hashing password, got: %v", err)
	}
	if hash == "StrongPassword123!" {
		t.Fatal("password hash must not equal plaintext")
	}

	if !CheckPassword("StrongPassword123!", hash) {
		t.Fatal("expected valid password to match hash")
	}
	if CheckPassword("WrongPassword!", hash) {
		t.Fatal("expected wrong password to fail verification")
	}

	if _, err := HashPassword(""); err != ErrEmptyPassword {
		t.Fatalf("expected ErrEmptyPassword, got %v", err)
	}
	if _, err := HashPassword(strings.Repeat("a", 73)); err != ErrPasswordTooLong {
		t.Fatalf("expected ErrPasswordTooLong, got %v", err)
	}
}

func TestJWTGenerateAndParse(t *testing.T) {
	mgr, err := NewJWTManager("super-secret-jwt-key-minimal-16-chars", 2*time.Hour)
	if err != nil {
		t.Fatalf("NewJWTManager error: %v", err)
	}

	userID := uuid.New()
	orgID := uuid.New()

	token, err := mgr.GenerateToken(userID, orgID, RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateToken error: %v", err)
	}

	claims, err := mgr.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken error: %v", err)
	}

	gotUserID, err := claims.UserID()
	if err != nil || gotUserID != userID {
		t.Fatalf("expected userID %s, got %s (err=%v)", userID, gotUserID, err)
	}
	if claims.OrgID != orgID {
		t.Fatalf("expected orgID %s, got %s", orgID, claims.OrgID)
	}
	if claims.Role != RoleAdmin {
		t.Fatalf("expected role %s, got %s", RoleAdmin, claims.Role)
	}

	// Wrong secret must fail
	otherMgr, _ := NewJWTManager("another-different-secret-key-1234", time.Hour)
	if _, err := otherMgr.ParseToken(token); err == nil {
		t.Fatal("expected ParseToken with wrong secret to fail")
	}

	// Invalid role must fail
	if _, err := mgr.GenerateToken(userID, orgID, "superadmin"); err != ErrInvalidRole {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}
}

func TestJWTExpiredAndAlgNoneRejected(t *testing.T) {
	secret := "super-secret-jwt-key-minimal-16-chars"
	mgr, _ := NewJWTManager(secret, time.Hour)

	// Expired token
	expiredClaims := Claims{
		OrgID: uuid.New(),
		Role:  RoleStaff,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.New().String(),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}
	expiredToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString([]byte(secret))
	if _, err := mgr.ParseToken(expiredToken); err == nil {
		t.Fatal("expected expired token to be rejected")
	}

	// alg: none attack token
	unsignedToken, _ := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{
		OrgID: uuid.New(),
		Role:  RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.New().String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	if _, err := mgr.ParseToken(unsignedToken); err == nil {
		t.Fatal("expected unsigned 'alg: none' token to be rejected")
	}
}
