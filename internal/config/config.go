package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv                 string
	Port                   string
	CORSAllowedOrigins     []string
	DatabaseURL            string
	JWTSecret              string
	JWTTTLHours            int
	AppEncryptionKey       []byte
	S3Endpoint             string
	S3Region               string
	S3Bucket               string
	S3AccessKeyID          string
	S3SecretAccessKey      string
	S3UsePathStyle         bool
	MaxUploadMB            int64
	AIMockMode             bool
	AIServiceURL           string
	InternalAPIKey         string
	RAGSimilarityThreshold float64
}

func Load() (*Config, error) {
	// Abaikan error jika file .env tidak ada (misal di production menggunakan OS env)
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:                 getEnv("APP_ENV", "development"),
		Port:                   getEnv("PORT", "8080"),
		CORSAllowedOrigins:     parseCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		DatabaseURL:            strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:              strings.TrimSpace(os.Getenv("JWT_SECRET")),
		JWTTTLHours:            24,
		S3Endpoint:             strings.TrimRight(strings.TrimSpace(os.Getenv("S3_ENDPOINT")), "/"),
		S3Region:               getEnv("S3_REGION", "ap-southeast-1"),
		S3Bucket:               strings.TrimSpace(os.Getenv("S3_BUCKET")),
		S3AccessKeyID:          strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID")),
		S3SecretAccessKey:      strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY")),
		S3UsePathStyle:         false,
		MaxUploadMB:            20,
		AIMockMode:             false,
		AIServiceURL:           strings.TrimRight(getEnv("AI_SERVICE_URL", "http://localhost:4111"), "/"),
		InternalAPIKey:         strings.TrimSpace(os.Getenv("INTERNAL_API_KEY")),
		RAGSimilarityThreshold: 0.35,
	}

	if v := strings.TrimSpace(os.Getenv("JWT_TTL_HOURS")); v != "" {
		hours, err := strconv.Atoi(v)
		if err != nil || hours <= 0 {
			return nil, fmt.Errorf("JWT_TTL_HOURS tidak valid: %q", v)
		}
		cfg.JWTTTLHours = hours
	}

	if v := strings.TrimSpace(os.Getenv("S3_USE_PATH_STYLE")); v != "" {
		usePathStyle, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("S3_USE_PATH_STYLE tidak valid: %q", v)
		}
		cfg.S3UsePathStyle = usePathStyle
	}

	if v := strings.TrimSpace(os.Getenv("MAX_UPLOAD_MB")); v != "" {
		mb, err := strconv.ParseInt(v, 10, 64)
		if err != nil || mb <= 0 {
			return nil, fmt.Errorf("MAX_UPLOAD_MB tidak valid: %q", v)
		}
		cfg.MaxUploadMB = mb
	}

	if v := strings.TrimSpace(os.Getenv("AI_MOCK_MODE")); v != "" {
		mock, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("AI_MOCK_MODE tidak valid: %q", v)
		}
		cfg.AIMockMode = mock
	}

	if v := strings.TrimSpace(os.Getenv("RAG_SIMILARITY_THRESHOLD")); v != "" {
		threshold, err := strconv.ParseFloat(v, 64)
		if err != nil || threshold < 0 || threshold > 1 {
			return nil, fmt.Errorf("RAG_SIMILARITY_THRESHOLD harus di antara 0.0 dan 1.0: %q", v)
		}
		cfg.RAGSimilarityThreshold = threshold
	}

	encKey, err := parseEncryptionKey(strings.TrimSpace(os.Getenv("APP_ENCRYPTION_KEY")))
	if err != nil {
		return nil, err
	}
	cfg.AppEncryptionKey = encKey

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL wajib diisi")
	}
	if len(c.JWTSecret) < 16 {
		return errors.New("JWT_SECRET wajib diisi (minimal 16 karakter)")
	}
	if c.S3Region == "" {
		return errors.New("S3_REGION wajib diisi")
	}
	if c.S3Bucket == "" {
		return errors.New("S3_BUCKET wajib diisi")
	}
	if c.S3AccessKeyID == "" {
		return errors.New("S3_ACCESS_KEY_ID wajib diisi")
	}
	if c.S3SecretAccessKey == "" {
		return errors.New("S3_SECRET_ACCESS_KEY wajib diisi")
	}
	if !c.AIMockMode && c.InternalAPIKey == "" {
		return errors.New("INTERNAL_API_KEY wajib diisi ketika AI_MOCK_MODE=false")
	}
	return nil
}

func parseEncryptionKey(raw string) ([]byte, error) {
	if raw == "" {
		return nil, errors.New("APP_ENCRYPTION_KEY wajib diisi (32 karakter ASCII atau 64 karakter hex)")
	}
	if len(raw) == 64 {
		decoded, err := hex.DecodeString(raw)
		if err == nil && len(decoded) == 32 {
			return decoded, nil
		}
	}
	if len(raw) == 32 {
		return []byte(raw), nil
	}
	return nil, fmt.Errorf("APP_ENCRYPTION_KEY harus tepat 32 byte (saat ini %d karakter)", len(raw))
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
