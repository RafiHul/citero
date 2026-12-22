package settings

import (
	"context"
	"errors"

	"citero-api/internal/auth"
	"citero-api/internal/crypto"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrLLMNotConfigured = errors.New("pengaturan LLM organisasi belum dikonfigurasi")

type SettingsService interface {
	GetLLMSettings(ctx context.Context, orgID uuid.UUID) (*LLMSettingsResponse, error)
	UpsertLLMSettings(ctx context.Context, actor *auth.Actor, in UpsertLLMSettingsInput) (*LLMSettingsResponse, error)
	GetDecryptedLLMConfig(ctx context.Context, orgID uuid.UUID) (*DecryptedLLMConfig, error)
}

type Service struct {
	db     *gorm.DB
	cipher *crypto.Cipher
}

func NewService(db *gorm.DB, cipher *crypto.Cipher) *Service {
	return &Service{
		db:     db,
		cipher: cipher,
	}
}
