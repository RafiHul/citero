package config

import (
	"testing"
)

func setBaseValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/citero?sslmode=disable")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("JWT_SECRET", "super-secret-jwt-key-minimal-32-characters")
	t.Setenv("APP_ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("S3_REGION", "ap-southeast-1")
	t.Setenv("S3_BUCKET", "citero-documents")
	t.Setenv("S3_ACCESS_KEY_ID", "AKIAIOSFODNN7PRODKEY")
	t.Setenv("S3_SECRET_ACCESS_KEY", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYPRODKEY")
	t.Setenv("AI_MOCK_MODE", "true")
}

func TestLoadSuccessAndValidation(t *testing.T) {
	setBaseValidEnv(t)
	t.Setenv("S3_ENDPOINT", "https://s3.example.com/")
	t.Setenv("S3_USE_PATH_STYLE", "true")
	t.Setenv("RAG_SIMILARITY_THRESHOLD", "0.4")
	t.Setenv("RL_AUTH_IP_PER_MIN", "15")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(cfg.AppEncryptionKey) != 32 {
		t.Fatalf("expected 32-byte encryption key, got %d", len(cfg.AppEncryptionKey))
	}
	if cfg.S3Endpoint != "https://s3.example.com" {
		t.Fatalf("expected trimmed S3 endpoint, got %q", cfg.S3Endpoint)
	}
	if cfg.RLAuthIPPerMin != 15 {
		t.Fatalf("expected RLAuthIPPerMin=15, got %d", cfg.RLAuthIPPerMin)
	}
}

func TestProductionRejectsMockAndExampleSecrets(t *testing.T) {
	// 1. AI_MOCK_MODE=true ditolak di production (termasuk "PRODUCTION" uppercase)
	setBaseValidEnv(t)
	t.Setenv("APP_ENV", "PRODUCTION")
	t.Setenv("AI_MOCK_MODE", "true")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when AI_MOCK_MODE=true in production")
	}

	// 2. Placeholder JWT_SECRET ("change-me-...") ditolak di production meski >= 32 karakter
	setBaseValidEnv(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("AI_MOCK_MODE", "false")
	t.Setenv("INTERNAL_API_KEY", "9f8e7d6c5b4a3210fedcba9876543210")
	t.Setenv("APP_ENCRYPTION_KEY", "a9b8c7d6e5f40312a9b8c7d6e5f40312a9b8c7d6e5f40312a9b8c7d6e5f40312")
	t.Setenv("JWT_SECRET", "change-me-in-production-min-32-chars")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for placeholder JWT_SECRET in production")
	}

	// 3. Kunci enkripsi contoh ("0123456789abcdef0123456789abcdef") ditolak di production
	t.Setenv("JWT_SECRET", "prod-random-jwt-secret-key-998877665544")
	t.Setenv("APP_ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for example APP_ENCRYPTION_KEY in production")
	}

	// 4. Secret production kuat lolos semua pemeriksaan
	t.Setenv("APP_ENCRYPTION_KEY", "a9b8c7d6e5f40312a9b8c7d6e5f40312a9b8c7d6e5f40312a9b8c7d6e5f40312")
	if _, err := Load(); err != nil {
		t.Fatalf("expected strong production config to pass, got: %v", err)
	}
}

func TestShortJWTSecretRejectedEverywhere(t *testing.T) {
	setBaseValidEnv(t)
	t.Setenv("JWT_SECRET", "only-20-chars-secret")
	if _, err := Load(); err == nil {
		t.Fatal("expected JWT_SECRET < 32 chars to be rejected")
	}
}

func TestLoadInvalidRedisURLAndProdPrivateLLMRejected(t *testing.T) {
	setBaseValidEnv(t)
	t.Setenv("REDIS_URL", "not-a-redis-url://bad")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid REDIS_URL")
	}

	setBaseValidEnv(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("AI_MOCK_MODE", "false")
	t.Setenv("INTERNAL_API_KEY", "9f8e7d6c5b4a3210fedcba9876543210")
	t.Setenv("APP_ENCRYPTION_KEY", "a9b8c7d6e5f40312a9b8c7d6e5f40312a9b8c7d6e5f40312a9b8c7d6e5f40312")
	t.Setenv("ALLOW_PRIVATE_LLM_URLS", "true")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when ALLOW_PRIVATE_LLM_URLS=true in production")
	}
}

func TestLoadHexEncryptionKey(t *testing.T) {
	setBaseValidEnv(t)
	t.Setenv("APP_ENCRYPTION_KEY", "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected valid 64-char hex key, got error: %v", err)
	}
	if len(cfg.AppEncryptionKey) != 32 {
		t.Fatalf("expected 32 decoded bytes, got %d", len(cfg.AppEncryptionKey))
	}
}

func TestLoadMissingS3Bucket(t *testing.T) {
	setBaseValidEnv(t)
	t.Setenv("S3_BUCKET", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error when S3_BUCKET is empty, got nil")
	}
}

func TestLoadInvalidEncryptionKey(t *testing.T) {
	setBaseValidEnv(t)
	t.Setenv("APP_ENCRYPTION_KEY", "too-short")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid encryption key length, got nil")
	}
}
