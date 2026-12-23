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

// validateSafeLLMBaseURL mencegah serangan SSRF melalui konfigurasi Base URL LLM organisasi.
func validateSafeLLMBaseURL(ctx context.Context, raw string, policy URLPolicy) string {
	if raw == "" {
		return "Base URL wajib diisi (contoh: https://openrouter.ai/api/v1)"
	}

	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "Base URL wajib berupa URL http/https yang valid"
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "Base URL tidak boleh menyertakan kredensial, query string, atau fragment"
	}
	if policy.RequireHTTPS && parsed.Scheme != "https" {
		return "Base URL wajib menggunakan HTTPS di environment production"
	}

	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	if host == "" {
		return "Host pada Base URL tidak valid"
	}

	if policy.AllowPrivateHosts {
		return ""
	}

	if isBlockedHostname(host) {
		return "Base URL tidak boleh mengarah ke host lokal atau internal"
	}

	// Jika host berupa literal IP (IPv4 / IPv6)
	if addr, parseErr := netip.ParseAddr(host); parseErr == nil {
		if isBlockedIP(addr) {
			return "Base URL tidak boleh mengarah ke alamat IP lokal, privat, atau metadata internal"
		}
		return ""
	}

	// Host berupa nama domain: resolusi DNS untuk menolak domain yang menunjuk ke IP internal
	if policy.ResolveHost == nil {
		return ""
	}
	resolveCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	ips, err := policy.ResolveHost(resolveCtx, host)
	if err != nil || len(ips) == 0 {
		return "Domain pada Base URL tidak dapat diverifikasi melalui DNS"
	}
	for _, ip := range ips {
		if isBlockedIP(ip) {
			return "Domain pada Base URL mengarah ke alamat IP privat atau internal yang dilarang"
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
