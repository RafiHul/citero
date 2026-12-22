package config

import (
	"testing"
)

func setBaseValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/citero?sslmode=disable")
	t.Setenv("JWT_SECRET", "super-secret-jwt-key-minimal-16-chars")
	t.Setenv("APP_ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("S3_REGION", "ap-southeast-1")
	t.Setenv("S3_BUCKET", "citero-documents")
	t.Setenv("S3_ACCESS_KEY_ID", "test-access-key")
	t.Setenv("S3_SECRET_ACCESS_KEY", "test-secret-key")
	t.Setenv("AI_MOCK_MODE", "true")
}

func TestLoadSuccessAndValidation(t *testing.T) {
	setBaseValidEnv(t)
	t.Setenv("S3_ENDPOINT", "https://s3.example.com/")
	t.Setenv("S3_USE_PATH_STYLE", "true")
	t.Setenv("RAG_SIMILARITY_THRESHOLD", "0.4")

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
	if !cfg.S3UsePathStyle {
		t.Fatal("expected S3UsePathStyle=true")
	}
	if cfg.RAGSimilarityThreshold != 0.4 {
		t.Fatalf("expected threshold 0.4, got %v", cfg.RAGSimilarityThreshold)
	}
}

func TestLoadHexEncryptionKey(t *testing.T) {
	setBaseValidEnv(t)
	// 64 hex chars = 32 bytes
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
