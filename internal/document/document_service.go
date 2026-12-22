package document

import (
	"bytes"
	"context"
	"log"
	"time"

	"citero-api/internal/auth"
	"citero-api/internal/httpx"
	"citero-api/internal/storage"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (s *Service) ListDocuments(ctx context.Context, orgID uuid.UUID, filter ListDocumentsFilter) (*ListDocumentsResponse, error) {
	cleanFilter, err := validateListFilter(filter)
	if err != nil {
		return nil, err
	}

	page, limit, offset := httpx.NormalizePagination(cleanFilter.page, cleanFilter.limit)

	query := applyDocumentFilters(s.db.WithContext(ctx).Model(&Document{}), orgID, cleanFilter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var rows []Document
	err = applyDocumentFilters(s.db.WithContext(ctx), orgID, cleanFilter).
		Preload("Division").
		Order("updated_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	items := make([]DocumentDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toDocumentDTO(r))
	}

	return &ListDocumentsResponse{
		Documents: items,
		Meta: PaginationMeta{
			Page:  page,
			Limit: limit,
			Total: total,
		},
	}, nil
}

func (s *Service) UploadDocument(ctx context.Context, actor *auth.Actor, in UploadDocumentInput) (*DocumentDTO, error) {
	clean, err := validateUploadInput(in, s.maxUploadBytes)
	if err != nil {
		return nil, err
	}

	if clean.divisionID != nil {
		if err := verifyDivisionInOrg(s.db.WithContext(ctx), actor.OrgID, *clean.divisionID); err != nil {
			return nil, err
		}
	}

	docID := uuid.New()
	s3Key := storage.BuildDocumentKey(actor.OrgID, docID, clean.fileType)

	err = s.storage.Upload(
		ctx,
		s3Key,
		clean.contentType,
		bytes.NewReader(in.FileBytes),
		int64(len(in.FileBytes)),
	)
	if err != nil {
		return nil, err
	}

	uploadedBy := actor.UserID
	now := time.Now()
	doc := Document{
		ID:             docID,
		OrganizationID: actor.OrgID,
		DivisionID:     clean.divisionID,
		UploadedBy:     &uploadedBy,
		Title:          clean.title,
		Version:        clean.version,
		AccessLevel:    clean.accessLevel,
		Status:         clean.status,
		IndexingStatus: IndexingProcessing,
		FileName:       clean.fileName,
		FileType:       clean.fileType,
		StoragePath:    s3Key,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.db.WithContext(ctx).Create(&doc).Error; err != nil {
		// Cleanup S3 best-effort jika penyimpanan DB gagal
		if delErr := s.storage.Delete(context.Background(), s3Key); delErr != nil {
			log.Printf("gagal rollback objek S3 %s: %v", s3Key, delErr)
		}
		return nil, err
	}

	loaded, err := loadDocumentWithDivision(s.db.WithContext(ctx), actor.OrgID, doc.ID)
	if err != nil {
		return nil, err
	}

	s.spawnIndexingJob(doc.ID, actor.OrgID, clean.fileName, clean.fileType, in.FileBytes)

	dto := toDocumentDTO(loaded)
	return &dto, nil
}

func (s *Service) UpdateDocument(ctx context.Context, actor *auth.Actor, docID uuid.UUID, in UpdateDocumentInput) (*DocumentDTO, error) {
	var updated Document
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		existing, findErr := loadDocumentWithDivision(tx, actor.OrgID, docID)
		if findErr != nil {
			return findErr
		}

		updates, effectiveDivID, valErr := buildDocumentUpdates(existing, in)
		if valErr != nil {
			return valErr
		}

		if effectiveDivID != nil {
			if err := verifyDivisionInOrg(tx, actor.OrgID, *effectiveDivID); err != nil {
				return err
			}
		}

		if err := tx.Model(&Document{}).
			Where("id = ? AND organization_id = ?", docID, actor.OrgID).
			Updates(updates).Error; err != nil {
			return err
		}

		var loadErr error
		updated, loadErr = loadDocumentWithDivision(tx, actor.OrgID, docID)
		return loadErr
	})
	if err != nil {
		return nil, err
	}

	dto := toDocumentDTO(updated)
	return &dto, nil
}

func (s *Service) DeleteDocument(ctx context.Context, orgID, docID uuid.UUID) error {
	doc, err := loadDocumentWithDivision(s.db.WithContext(ctx), orgID, docID)
	if err != nil {
		return err
	}

	if err := s.db.WithContext(ctx).
		Where("id = ? AND organization_id = ?", docID, orgID).
		Delete(&Document{}).Error; err != nil {
		return err
	}

	if err := s.storage.Delete(ctx, doc.StoragePath); err != nil {
		log.Printf("peringatan: dokumen %s terhapus dari DB namun gagal menghapus objek S3 %s: %v", docID, doc.StoragePath, err)
	}

	return nil
}
