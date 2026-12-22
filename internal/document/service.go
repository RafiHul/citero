package document

import (
	"context"
	"errors"
	"sync"

	"citero-api/internal/aiclient"
	"citero-api/internal/auth"
	"citero-api/internal/storage"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrDocumentNotFound = errors.New("dokumen tidak ditemukan")

type DocumentService interface {
	ListDocuments(ctx context.Context, orgID uuid.UUID, filter ListDocumentsFilter) (*ListDocumentsResponse, error)
	UploadDocument(ctx context.Context, actor *auth.Actor, in UploadDocumentInput) (*DocumentDTO, error)
	UpdateDocument(ctx context.Context, actor *auth.Actor, docID uuid.UUID, in UpdateDocumentInput) (*DocumentDTO, error)
	DeleteDocument(ctx context.Context, orgID, docID uuid.UUID) error
}

type Service struct {
	db             *gorm.DB
	storage        storage.ObjectStorage
	ai             aiclient.Client
	maxUploadBytes int64
	wg             sync.WaitGroup
}

func NewService(db *gorm.DB, store storage.ObjectStorage, ai aiclient.Client, maxUploadMB int64) *Service {
	if maxUploadMB <= 0 {
		maxUploadMB = 20
	}
	return &Service{
		db:             db,
		storage:        store,
		ai:             ai,
		maxUploadBytes: maxUploadMB * 1024 * 1024,
	}
}

// WaitIndexingJobs menunggu seluruh background worker indexing selesai (berguna untuk graceful shutdown & test).
func (s *Service) WaitIndexingJobs() {
	s.wg.Wait()
}
