package settings

import (
	"time"

	"github.com/google/uuid"
)

type OrganizationLLMSetting struct {
	OrganizationID  uuid.UUID  `gorm:"type:uuid;column:organization_id;primaryKey"`
	BaseURL         string     `gorm:"column:base_url;not null"`
	APIKeyEncrypted string     `gorm:"column:api_key_encrypted;not null"`
	ModelName       string     `gorm:"column:model_name;not null"`
	Temperature     float32    `gorm:"column:temperature;not null;default:0.1"`
	MaxTokens       int        `gorm:"column:max_tokens;not null;default:1024"`
	UpdatedBy       *uuid.UUID `gorm:"type:uuid;column:updated_by"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
}

func (OrganizationLLMSetting) TableName() string {
	return "organization_llm_settings"
}

type LLMSettingsDTO struct {
	BaseURL      string    `json:"base_url"`
	APIKeyMasked string    `json:"api_key_masked"`
	ModelName    string    `json:"model_name"`
	Temperature  float32   `json:"temperature"`
	MaxTokens    int       `json:"max_tokens"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type LLMSettingsResponse struct {
	IsConfigured bool            `json:"is_configured"`
	Settings     *LLMSettingsDTO `json:"settings"`
}

type UpsertLLMSettingsInput struct {
	BaseURL     string   `json:"base_url"`
	APIKey      string   `json:"api_key"`
	ModelName   string   `json:"model_name"`
	Temperature *float32 `json:"temperature"`
	MaxTokens   *int     `json:"max_tokens"`
}

// DecryptedLLMConfig hanya digunakan secara internal oleh modul chat saat memanggil Mastra AI Service.
type DecryptedLLMConfig struct {
	BaseURL     string  `json:"base_url"`
	APIKey      string  `json:"api_key"`
	ModelName   string  `json:"model_name"`
	Temperature float32 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
}
