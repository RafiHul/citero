package document

import (
	"context"
	"errors"
	"log"
	"time"

	"citero-api/internal/aiclient"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

func (s *Service) spawnIndexingJob(docID, orgID uuid.UUID, fileName, fileType string, fileBytes []byte) {
	// Salin slice byte agar aman dipakai di goroutine setelah HTTP request selesai
	copied := make([]byte, len(fileBytes))
	copy(copied, fileBytes)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()

		s.runIndexingJob(ctx, docID, orgID, fileName, fileType, copied)
	}()
}

func (s *Service) runIndexingJob(ctx context.Context, docID, orgID uuid.UUID, fileName, fileType string, fileBytes []byte) {
	chunks, err := s.ai.Ingest(ctx, fileName, fileType, fileBytes)
	if err != nil {
		errMsg := formatIndexingError(err)
		if markErr := s.markIndexingFailed(ctx, docID, orgID, errMsg); markErr != nil {
			log.Printf("gagal menyimpan status failed untuk dokumen %s: %v", docID, markErr)
		}
		return
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Pastikan dokumen masih ada (belum dihapus Admin saat proses ingest berjalan)
		var count int64
		if err := tx.Model(&Document{}).Where("id = ? AND organization_id = ?", docID, orgID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return nil
		}

		if err := tx.Where("document_id = ? AND organization_id = ?", docID, orgID).Delete(&DocumentChunk{}).Error; err != nil {
			return err
		}

		rows := make([]DocumentChunk, 0, len(chunks))
		now := time.Now()
		for _, ch := range chunks {
			rows = append(rows, DocumentChunk{
				ID:             uuid.New(),
				OrganizationID: orgID,
				DocumentID:     docID,
				ChunkIndex:     ch.ChunkIndex,
				PageNumber:     ch.PageNumber,
				SectionTitle:   ch.SectionTitle,
				Content:        ch.Content,
				Embedding:      pgvector.NewVector(ch.Embedding),
				CreatedAt:      now,
			})
		}

		if len(rows) > 0 {
			if err := tx.CreateInBatches(&rows, 100).Error; err != nil {
				return err
			}
		}

		return tx.Model(&Document{}).
			Where("id = ? AND organization_id = ?", docID, orgID).
			Updates(map[string]any{
				"indexing_status": IndexingReady,
				"indexing_error":  nil,
				"updated_at":      now,
			}).Error
	})
	if err != nil {
		log.Printf("gagal menyimpan chunks untuk dokumen %s: %v", docID, err)
		_ = s.markIndexingFailed(ctx, docID, orgID, "Gagal menyimpan indeks dokumen ke database")
	}
}

func (s *Service) markIndexingFailed(ctx context.Context, docID, orgID uuid.UUID, message string) error {
	return s.db.WithContext(ctx).
		Model(&Document{}).
		Where("id = ? AND organization_id = ?", docID, orgID).
		Updates(map[string]any{
			"indexing_status": IndexingFailed,
			"indexing_error":  message,
			"updated_at":      time.Now(),
		}).Error
}

func formatIndexingError(err error) string {
	var valErr *aiclient.IngestValidationError
	if errors.As(err, &valErr) && valErr.Message != "" {
		return valErr.Message
	}
	return "Gagal mengekstrak dan mengindeks dokumen melalui layanan AI"
}
