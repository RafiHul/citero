package settings

import (
	"context"
	"errors"
	"net"
	"net/netip"

	"citero-api/internal/auth"
	"citero-api/internal/crypto"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrLLMNotConfigured  = errors.New("pengaturan LLM organisasi belum dikonfigurasi")
	ErrUnsafeLLMBaseURL  = errors.New("base URL LLM organisasi diblokir oleh kebijakan keamanan jaringan")
)

type HostResolver func(ctx context.Context, host string) ([]netip.Addr, error)

type URLPolicy struct {
	RequireHTTPS      bool
	AllowPrivateHosts bool
	ResolveHost       HostResolver
}

func DefaultURLPolicy(appEnv string, allowPrivateHosts bool) URLPolicy {
	return URLPolicy{
		RequireHTTPS:      appEnv == "production" && !allowPrivateHosts,
		AllowPrivateHosts: allowPrivateHosts,
		ResolveHost: func(ctx context.Context, host string) ([]netip.Addr, error) {
			return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		},
	}
}

type SettingsService interface {
	GetLLMSettings(ctx context.Context, orgID uuid.UUID) (*LLMSettingsResponse, error)
	UpsertLLMSettings(ctx context.Context, actor *auth.Actor, in UpsertLLMSettingsInput) (*LLMSettingsResponse, error)
	GetDecryptedLLMConfig(ctx context.Context, orgID uuid.UUID) (*DecryptedLLMConfig, error)
}

type Service struct {
	db        *gorm.DB
	cipher    *crypto.Cipher
	urlPolicy URLPolicy
}

func NewService(db *gorm.DB, cipher *crypto.Cipher, policy ...URLPolicy) *Service {
	p := DefaultURLPolicy("development", false)
	if len(policy) > 0 {
		p = policy[0]
		if p.ResolveHost == nil {
			p.ResolveHost = DefaultURLPolicy("development", p.AllowPrivateHosts).ResolveHost
		}
	}
	return &Service{
		db:        db,
		cipher:    cipher,
		urlPolicy: p,
	}
}
