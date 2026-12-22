package settings

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"citero-api/internal/auth"
	"citero-api/internal/crypto"
	"citero-api/internal/httpx"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	defaultTemperature float32 = 0.1
	defaultMaxTokens   int     = 1024
)

type cleanUpsertLLM struct {
	baseURL     string
	apiKey      string
	modelName   string
	temperature float32
	maxTokens   int
}

func validateUpsertInput(in UpsertLLMSettingsInput) (*cleanUpsertLLM, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	apiKey := strings.TrimSpace(in.APIKey)
	modelName := strings.TrimSpace(in.ModelName)

	temperature := defaultTemperature
	if in.Temperature != nil {
		temperature = *in.Temperature
	}

	maxTokens := defaultMaxTokens
	if in.MaxTokens != nil {
		maxTokens = *in.MaxTokens
	}

	fields := make(map[string]string)
	if !isValidHTTPBaseURL(baseURL) {
		fields["base_url"] = "Base URL wajib berupa URL http/https yang valid (contoh: https://openrouter.ai/api/v1)"
	}
	if modelName == "" || len(modelName) > 150 {
		fields["model_name"] = "Nama model wajib diisi (maksimal 150 karakter)"
	}
	if temperature < 0.0 || temperature > 2.0 {
		fields["temperature"] = "Temperature harus berada di rentang 0.0 hingga 2.0"
	}
	if maxTokens < 64 || maxTokens > 16384 {
		fields["max_tokens"] = "Max tokens harus berada di rentang 64 hingga 16384"
	}

	if len(fields) > 0 {
		return nil, httpx.NewValidationFault(fields)
	}

	return &cleanUpsertLLM{
		baseURL:     baseURL,
		apiKey:      apiKey,
		modelName:   modelName,
		temperature: temperature,
		maxTokens:   maxTokens,
	}, nil
}

func isValidHTTPBaseURL(raw string) bool {
	if raw == "" {
		return false
	}
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	if parsed.Host == "" || parsed.User != nil {
		return false
	}
	return true
}

func findLLMSetting(db *gorm.DB, orgID uuid.UUID) (*OrganizationLLMSetting, error) {
	var row OrganizationLLMSetting
	err := db.Where("organization_id = ?", orgID).First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func resolveEncryptedAPIKey(cipher *crypto.Cipher, existing *OrganizationLLMSetting, newRawKey string) (string, error) {
	if existing == nil && newRawKey == "" {
		return "", httpx.SingleFieldFault("api_key", "API Key wajib diisi saat pengaturan pertama kali")
	}
	if newRawKey == "" {
		return existing.APIKeyEncrypted, nil
	}
	return cipher.Encrypt(newRawKey)
}

func persistLLMSetting(
	tx *gorm.DB,
	actor *auth.Actor,
	existing *OrganizationLLMSetting,
	clean *cleanUpsertLLM,
	encryptedKey string,
) (OrganizationLLMSetting, error) {
	updatedBy := actor.UserID
	now := time.Now()

	if existing == nil {
		created := OrganizationLLMSetting{
			OrganizationID:  actor.OrgID,
			BaseURL:         clean.baseURL,
			APIKeyEncrypted: encryptedKey,
			ModelName:       clean.modelName,
			Temperature:     clean.temperature,
			MaxTokens:       clean.maxTokens,
			UpdatedBy:       &updatedBy,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		return created, tx.Create(&created).Error
	}

	updates := map[string]any{
		"base_url":          clean.baseURL,
		"api_key_encrypted": encryptedKey,
		"model_name":        clean.modelName,
		"temperature":       clean.temperature,
		"max_tokens":        clean.maxTokens,
		"updated_by":        updatedBy,
		"updated_at":        now,
	}
	if err := tx.Model(&OrganizationLLMSetting{}).
		Where("organization_id = ?", actor.OrgID).
		Updates(updates).Error; err != nil {
		return OrganizationLLMSetting{}, err
	}

	var saved OrganizationLLMSetting
	err := tx.Where("organization_id = ?", actor.OrgID).First(&saved).Error
	return saved, err
}

func toMaskedResponse(cipher *crypto.Cipher, row OrganizationLLMSetting) (*LLMSettingsResponse, error) {
	plainKey, err := cipher.Decrypt(row.APIKeyEncrypted)
	if err != nil {
		return nil, err
	}

	return &LLMSettingsResponse{
		IsConfigured: true,
		Settings: &LLMSettingsDTO{
			BaseURL:      row.BaseURL,
			APIKeyMasked: crypto.MaskAPIKey(plainKey),
			ModelName:    row.ModelName,
			Temperature:  row.Temperature,
			MaxTokens:    row.MaxTokens,
			UpdatedAt:    row.UpdatedAt,
		},
	}, nil
}

func toDecryptedConfig(cipher *crypto.Cipher, row OrganizationLLMSetting) (*DecryptedLLMConfig, error) {
	plainKey, err := cipher.Decrypt(row.APIKeyEncrypted)
	if err != nil {
		return nil, err
	}

	return &DecryptedLLMConfig{
		BaseURL:     row.BaseURL,
		APIKey:      plainKey,
		ModelName:   row.ModelName,
		Temperature: row.Temperature,
		MaxTokens:   row.MaxTokens,
	}, nil
}
