package config

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	AppEnv                 string
	Port                   string
	CORSAllowedOrigins     []string
	TrustedProxies         []string
	MaxJSONBodyBytes       int64
	DatabaseURL            string
	RedisURL               string
	RLAuthIPPerMin         int64
	RLLoginMaxFailures     int64
	RLLoginLockoutMin      int
	RLChatUserPerMin       int64
	RLUploadOrgPerMin      int64
	RLEmbedOrgPerDay       int64
	JWTSecret              string
	JWTTTLHours            int
	AppEncryptionKey       []byte
	rawEncryptionKey       string
	AllowPrivateLLMURLs    bool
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

	rawEncKey := strings.TrimSpace(os.Getenv("APP_ENCRYPTION_KEY"))

	cfg := &Config{
		AppEnv:                 strings.ToLower(getEnv("APP_ENV", "development")),
		Port:                   getEnv("PORT", "8080"),
		CORSAllowedOrigins:     parseCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		TrustedProxies:         parseCSV(os.Getenv("TRUSTED_PROXIES")),
		MaxJSONBodyBytes:       1 << 20, // 1 MB
		DatabaseURL:            strings.TrimSpace(os.Getenv("DATABASE_URL")),
		RedisURL:               getEnv("REDIS_URL", "redis://localhost:6379/0"),
		RLAuthIPPerMin:         10,
		RLLoginMaxFailures:     5,
		RLLoginLockoutMin:      15,
		RLChatUserPerMin:       20,
		RLUploadOrgPerMin:      10,
		RLEmbedOrgPerDay:       1000,
		JWTSecret:              strings.TrimSpace(os.Getenv("JWT_SECRET")),
		JWTTTLHours:            24,
		rawEncryptionKey:       rawEncKey,
		AllowPrivateLLMURLs:    false,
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

	var err error
	if cfg.MaxJSONBodyBytes, err = parsePositiveInt64Env("MAX_JSON_BODY_BYTES", cfg.MaxJSONBodyBytes); err != nil {
		return nil, err
	}
	if cfg.RLAuthIPPerMin, err = parsePositiveInt64Env("RL_AUTH_IP_PER_MIN", cfg.RLAuthIPPerMin); err != nil {
		return nil, err
	}
	if cfg.RLLoginMaxFailures, err = parsePositiveInt64Env("RL_LOGIN_MAX_FAILURES", cfg.RLLoginMaxFailures); err != nil {
		return nil, err
	}
	if cfg.RLLoginLockoutMin, err = parsePositiveIntEnv("RL_LOGIN_LOCKOUT_MIN", cfg.RLLoginLockoutMin); err != nil {
		return nil, err
	}
	if cfg.RLChatUserPerMin, err = parsePositiveInt64Env("RL_CHAT_USER_PER_MIN", cfg.RLChatUserPerMin); err != nil {
		return nil, err
	}
	if cfg.RLUploadOrgPerMin, err = parsePositiveInt64Env("RL_UPLOAD_ORG_PER_MIN", cfg.RLUploadOrgPerMin); err != nil {
		return nil, err
	}
	if cfg.RLEmbedOrgPerDay, err = parsePositiveInt64Env("RL_EMBED_ORG_PER_DAY", cfg.RLEmbedOrgPerDay); err != nil {
		return nil, err
	}
	if cfg.JWTTTLHours, err = parsePositiveIntEnv("JWT_TTL_HOURS", cfg.JWTTTLHours); err != nil {
		return nil, err
	}
	if cfg.MaxUploadMB, err = parsePositiveInt64Env("MAX_UPLOAD_MB", cfg.MaxUploadMB); err != nil {
		return nil, err
	}

	if cfg.AllowPrivateLLMURLs, err = parseBoolEnv("ALLOW_PRIVATE_LLM_URLS", false); err != nil {
		return nil, err
	}
	if cfg.S3UsePathStyle, err = parseBoolEnv("S3_USE_PATH_STYLE", false); err != nil {
		return nil, err
	}
	if cfg.AIMockMode, err = parseBoolEnv("AI_MOCK_MODE", false); err != nil {
		return nil, err
	}

	if v := strings.TrimSpace(os.Getenv("RAG_SIMILARITY_THRESHOLD")); v != "" {
		threshold, parseErr := strconv.ParseFloat(v, 64)
		if parseErr != nil || threshold < 0 || threshold > 1 {
			return nil, fmt.Errorf("RAG_SIMILARITY_THRESHOLD harus di antara 0.0 dan 1.0: %q", v)
		}
		cfg.RAGSimilarityThreshold = threshold
	}

	encKey, err := parseEncryptionKey(rawEncKey)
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
	if _, err := redis.ParseURL(c.RedisURL); err != nil {
		return fmt.Errorf("REDIS_URL tidak valid: %w", err)
	}
	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET wajib diisi minimal 32 karakter")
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

	if c.AppEnv == "production" {
		if c.AllowPrivateLLMURLs {
			return errors.New("ALLOW_PRIVATE_LLM_URLS tidak boleh diaktifkan di environment production")
		}
		if c.AIMockMode {
			return errors.New("AI_MOCK_MODE tidak boleh diaktifkan di environment production")
		}
		if isPlaceholderSecret(c.JWTSecret) {
			return errors.New("JWT_SECRET masih menggunakan nilai contoh/placeholder yang tidak aman untuk production")
		}
		if isWeakOrExampleEncryptionKey(c.rawEncryptionKey, c.AppEncryptionKey) {
			return errors.New("APP_ENCRYPTION_KEY masih menggunakan kunci contoh/lemah yang tidak aman untuk production")
		}
		if isPlaceholderSecret(c.InternalAPIKey) || len(c.InternalAPIKey) < 24 {
			return errors.New("INTERNAL_API_KEY wajib menggunakan secret acak minimal 24 karakter di production")
		}
		if isPlaceholderSecret(c.S3AccessKeyID) || isPlaceholderSecret(c.S3SecretAccessKey) {
			return errors.New("kredensial S3 masih menggunakan nilai contoh/placeholder di production")
		}
	}

	return nil
}

func isPlaceholderSecret(val string) bool {
	lower := strings.ToLower(strings.TrimSpace(val))
	for _, marker := range []string{"change-me", "changeme", "placeholder", "example", "your-secret"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func isWeakOrExampleEncryptionKey(raw string, decoded []byte) bool {
	if isPlaceholderSecret(raw) {
		return true
	}
	lower := strings.ToLower(raw)
	if lower == "0123456789abcdef0123456789abcdef" ||
		lower == "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f" {
		return true
	}
	if len(decoded) > 0 && bytes.Count(decoded, decoded[:1]) == len(decoded) {
		return true
	}
	return false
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

func parsePositiveIntEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("%s tidak valid: %q", key, raw)
	}
	return v, nil
}

func parsePositiveInt64Env(key string, fallback int64) (int64, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("%s tidak valid: %q", key, raw)
	}
	return v, nil
}

func parseBoolEnv(key string, fallback bool) (bool, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s tidak valid: %q", key, raw)
	}
	return v, nil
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
