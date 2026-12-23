package settings

import (
	"context"

	"citero-api/internal/auth"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (s *Service) GetLLMSettings(ctx context.Context, orgID uuid.UUID) (*LLMSettingsResponse, error) {
	row, err := findLLMSetting(s.db.WithContext(ctx), orgID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return &LLMSettingsResponse{
			IsConfigured: false,
			Settings:     nil,
		}, nil
	}

	return toMaskedResponse(s.cipher, *row)
}

func (s *Service) UpsertLLMSettings(ctx context.Context, actor *auth.Actor, in UpsertLLMSettingsInput) (*LLMSettingsResponse, error) {
	clean, err := validateUpsertInput(ctx, in, s.urlPolicy)
	if err != nil {
		return nil, err
	}

	var saved OrganizationLLMSetting
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		existing, findErr := findLLMSetting(tx, actor.OrgID)
		if findErr != nil {
			return findErr
		}

		encryptedKey, keyErr := resolveEncryptedAPIKey(s.cipher, existing, clean.apiKey)
		if keyErr != nil {
			return keyErr
		}

		var saveErr error
		saved, saveErr = persistLLMSetting(tx, actor, existing, clean, encryptedKey)
		return saveErr
	})
	if err != nil {
		return nil, err
	}

	return toMaskedResponse(s.cipher, saved)
}

func (s *Service) GetDecryptedLLMConfig(ctx context.Context, orgID uuid.UUID) (*DecryptedLLMConfig, error) {
	row, err := findLLMSetting(s.db.WithContext(ctx), orgID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrLLMNotConfigured
	}

	// Time-of-use SSRF re-validation (mencegah DNS rebinding setelah penyimpanan awal)
	if msg := validateSafeLLMBaseURL(ctx, row.BaseURL, s.urlPolicy); msg != "" {
		return nil, ErrUnsafeLLMBaseURL
	}

	return toDecryptedConfig(s.cipher, *row)
}
