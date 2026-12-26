package settings

import (
	"context"
	"errors"
	"net/netip"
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

var (
	cgnatPrefix    = netip.MustParsePrefix("100.64.0.0/10")
	thisNetPrefix  = netip.MustParsePrefix("0.0.0.0/8")
	reservedPrefix = netip.MustParsePrefix("240.0.0.0/4")
	benchPrefix    = netip.MustParsePrefix("198.18.0.0/15")
)

type cleanUpsertLLM struct {
	baseURL     string
	apiKey      string
	modelName   string
	temperature float32
	maxTokens   int
}

func validateUpsertInput(ctx context.Context, in UpsertLLMSettingsInput, policy URLPolicy) (*cleanUpsertLLM, error) {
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
	if urlErrMsg := validateSafeLLMBaseURL(ctx, baseURL, policy); urlErrMsg != "" {
		fields["base_url"] = urlErrMsg
	}
	if modelName == "" || len(modelName) > 150 {
		fields["model_name"] = "Model name is required (maximum 150 characters)"
	}
	if temperature < 0.0 || temperature > 2.0 {
		fields["temperature"] = "Temperature must be between 0.0 and 2.0"
	}
	if maxTokens < 64 || maxTokens > 16384 {
		fields["max_tokens"] = "Max tokens must be between 64 and 16384"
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

func validateSafeLLMBaseURL(ctx context.Context, raw string, policy URLPolicy) string {
	if raw == "" {
		return "Base URL is required (for example https://openrouter.ai/api/v1)"
	}

	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "Base URL must be a valid http:// or https:// URL"
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "Base URL must not include credentials, query strings, or URL fragments"
	}
	if policy.RequireHTTPS && parsed.Scheme != "https" {
		return "Base URL must use HTTPS in production"
	}

	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	if host == "" {
		return "Invalid hostname in Base URL"
	}

	if policy.AllowPrivateHosts {
		return ""
	}

	if isBlockedHostname(host) {
		return "Base URL must not point to localhost or internal hosts"
	}

	if addr, parseErr := netip.ParseAddr(host); parseErr == nil {
		if isBlockedIP(addr) {
			return "Base URL must not point to local, private, or internal metadata IP addresses"
		}
		return ""
	}

	if policy.ResolveHost == nil {
		return ""
	}
	resolveCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	ips, err := policy.ResolveHost(resolveCtx, host)
	if err != nil || len(ips) == 0 {
		return "Base URL domain could not be verified via DNS"
	}
	for _, ip := range ips {
		if isBlockedIP(ip) {
			return "Base URL domain resolves to a forbidden private or internal IP address"
		}
	}

	return ""
}

func isBlockedHostname(host string) bool {
	if host == "localhost" || host == "metadata.google.internal" {
		return true
	}
	for _, suffix := range []string{".localhost", ".local", ".internal", ".home.arpa"} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}

func isBlockedIP(addr netip.Addr) bool {
	unmapped := addr.Unmap()
	if !unmapped.IsValid() {
		return true
	}
	if !unmapped.IsGlobalUnicast() ||
		unmapped.IsLoopback() ||
		unmapped.IsPrivate() ||
		unmapped.IsLinkLocalUnicast() ||
		unmapped.IsLinkLocalMulticast() ||
		unmapped.IsMulticast() ||
		unmapped.IsUnspecified() {
		return true
	}
	if cgnatPrefix.Contains(unmapped) ||
		thisNetPrefix.Contains(unmapped) ||
		reservedPrefix.Contains(unmapped) ||
		benchPrefix.Contains(unmapped) {
		return true
	}
	return false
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
		return "", httpx.SingleFieldFault("api_key", "API key is required for initial LLM setup")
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
