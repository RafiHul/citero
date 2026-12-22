package chat

import (
	"context"

	"citero-api/internal/auth"
	"citero-api/internal/document"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PGVectorRepository struct {
	db *gorm.DB
}

func NewPGVectorRepository(db *gorm.DB) *PGVectorRepository {
	return &PGVectorRepository{db: db}
}

// SearchAuthorizedChunks menjalankan pre-retrieval RBAC + multi-tenant filtering menggunakan GORM Model,
// relasi InnerJoins("Document"), dan Scopes sebelum potongan dokumen dikirim ke layanan AI.
func (r *PGVectorRepository) SearchAuthorizedChunks(
	ctx context.Context,
	actor *auth.Actor,
	queryVec []float32,
	threshold float64,
	limit int,
) ([]RetrievedChunk, error) {
	if limit <= 0 {
		limit = DefaultTopK
	}
	vec := pgvector.NewVector(queryVec)

	var rows []RetrievedChunk
	err := r.db.WithContext(ctx).
		Model(&document.DocumentChunk{}).
		Scopes(authorizedChunkScope(actor)).
		Select(
			`document_chunks.id AS chunk_id,
			 document_chunks.document_id,
			 "Document".title AS document_title,
			 "Document".version,
			 document_chunks.page_number,
			 document_chunks.section_title,
			 document_chunks.content,
			 (1 - (document_chunks.embedding <=> ?::vector)) AS similarity`,
			vec,
		).
		Where("(1 - (document_chunks.embedding <=> ?::vector)) >= ?", vec, threshold).
		Order(clause.Expr{
			SQL:  "document_chunks.embedding <=> ?::vector ASC",
			Vars: []any{vec},
		}).
		Limit(limit).
		Scan(&rows).Error

	return rows, err
}

// GetAuthorizedChunkByID memverifikasi RBAC penuh menggunakan GORM Model & Scope yang sama sebelum mengembalikan teks asli chunk.
func (r *PGVectorRepository) GetAuthorizedChunkByID(
	ctx context.Context,
	actor *auth.Actor,
	chunkID uuid.UUID,
) (*ChunkDetailDTO, error) {
	var out ChunkDetailDTO
	tx := r.db.WithContext(ctx).
		Model(&document.DocumentChunk{}).
		Scopes(authorizedChunkScope(actor)).
		Select(
			`document_chunks.id,
			 document_chunks.document_id,
			 "Document".title AS document_title,
			 "Document".version,
			 document_chunks.page_number,
			 document_chunks.section_title,
			 document_chunks.content`,
		).
		Where("document_chunks.id = ?", chunkID).
		Limit(1).
		Scan(&out)

	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 || out.ID == uuid.Nil {
		return nil, ErrChunkNotFound
	}
	return &out, nil
}

// authorizedChunkScope menggunakan relasi ORM InnerJoins("Document") untuk mengunci isolasi multi-tenant, status publikasi, dan peran RBAC.
func authorizedChunkScope(actor *auth.Actor) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		q := db.
			InnerJoins("Document").
			Where(`document_chunks.organization_id = ? AND "Document".organization_id = ?`, actor.OrgID, actor.OrgID).
			Where(`"Document".status = ? AND "Document".indexing_status = ?`, document.StatusPublished, document.IndexingReady)

		if actor.Role == auth.RoleAdmin {
			return q.Where(`"Document".access_level IN ?`, []string{
				document.AccessAllStaff,
				document.AccessDivisionOnly,
				document.AccessManagerOnly,
			})
		}

		if len(actor.DivisionIDs) == 0 {
			return q.Where(`"Document".access_level = ?`, document.AccessAllStaff)
		}

		return q.Where(
			`("Document".access_level = ? OR ("Document".access_level = ? AND "Document".division_id IN ?))`,
			document.AccessAllStaff,
			document.AccessDivisionOnly,
			actor.DivisionIDs,
		)
	}
}
