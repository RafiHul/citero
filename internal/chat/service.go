package chat

import (
	"context"
	"errors"

	"citero-api/internal/aiclient"
	"citero-api/internal/auth"
	"citero-api/internal/settings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrSessionNotFound = errors.New("sesi percakapan tidak ditemukan")
	ErrChunkNotFound   = errors.New("potongan dokumen tidak ditemukan")
)

type LLMConfigProvider interface {
	GetDecryptedLLMConfig(ctx context.Context, orgID uuid.UUID) (*settings.DecryptedLLMConfig, error)
}

type ChunkRepository interface {
	SearchAuthorizedChunks(ctx context.Context, actor *auth.Actor, queryVec []float32, threshold float64, limit int) ([]RetrievedChunk, error)
	GetAuthorizedChunkByID(ctx context.Context, actor *auth.Actor, chunkID uuid.UUID) (*ChunkDetailDTO, error)
}

type ChatService interface {
	Ask(ctx context.Context, actor *auth.Actor, in AskRequest) (*AskResponse, error)
	ListSessions(ctx context.Context, actor *auth.Actor, page, limit int) (*ListSessionsResponse, error)
	GetSessionMessages(ctx context.Context, actor *auth.Actor, sessionID uuid.UUID) (*SessionMessagesResponse, error)
	GetChunkDetail(ctx context.Context, actor *auth.Actor, chunkID uuid.UUID) (*ChunkDetailDTO, error)
}

type Service struct {
	db                  *gorm.DB
	chunks              ChunkRepository
	llmSettings         LLMConfigProvider
	ai                  aiclient.Client
	similarityThreshold float64
}

func NewService(
	db *gorm.DB,
	chunks ChunkRepository,
	llmSettings LLMConfigProvider,
	ai aiclient.Client,
	similarityThreshold float64,
) *Service {
	if similarityThreshold <= 0 {
		similarityThreshold = 0.35
	}
	return &Service{
		db:                  db,
		chunks:              chunks,
		llmSettings:         llmSettings,
		ai:                  ai,
		similarityThreshold: similarityThreshold,
	}
}
