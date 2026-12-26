package document

import (
	"time"

	"citero-api/internal/auth"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

const (
	AccessAllStaff     = "all_staff"
	AccessDivisionOnly = "division_only"
	AccessManagerOnly  = "manager_only"

	StatusDraft     = "draft"
	StatusPublished = "published"

	IndexingProcessing = "processing"
	IndexingReady      = "ready"
	IndexingFailed     = "failed"
)

type Document struct {
	ID             uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID uuid.UUID      `gorm:"type:uuid;column:organization_id;not null"`
	DivisionID     *uuid.UUID     `gorm:"type:uuid;column:division_id"`
	Division       *auth.Division `gorm:"foreignKey:DivisionID"`
	UploadedBy     *uuid.UUID     `gorm:"type:uuid;column:uploaded_by"`
	Title          string         `gorm:"column:title;not null"`
	Version        string         `gorm:"column:version;not null;default:'v1.0'"`
	AccessLevel    string         `gorm:"column:access_level;not null"`
	Status         string         `gorm:"column:status;not null;default:'draft'"`
	IndexingStatus string         `gorm:"column:indexing_status;not null;default:'processing'"`
	IndexingError  *string        `gorm:"column:indexing_error"`
	FileName       string         `gorm:"column:file_name;not null"`
	FileType       string         `gorm:"column:file_type;not null"`
	StoragePath    string         `gorm:"column:storage_path;not null"`
	CreatedAt      time.Time      `gorm:"column:created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at"`
}

func (Document) TableName() string {
	return "documents"
}

type DocumentChunk struct {
	ID             uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID uuid.UUID       `gorm:"type:uuid;column:organization_id;not null"`
	DocumentID     uuid.UUID       `gorm:"type:uuid;column:document_id;not null"`
	Document       *Document       `gorm:"foreignKey:DocumentID"`
	ChunkIndex     int             `gorm:"column:chunk_index;not null"`
	PageNumber     *int            `gorm:"column:page_number"`
	SectionTitle   *string         `gorm:"column:section_title"`
	Content        string          `gorm:"column:content;not null"`
	Embedding      pgvector.Vector `gorm:"type:vector(1536);column:embedding;not null"`
	CreatedAt      time.Time       `gorm:"column:created_at"`
}

func (DocumentChunk) TableName() string {
	return "document_chunks"
}

type DocumentDTO struct {
	ID             uuid.UUID         `json:"id"`
	Title          string            `json:"title"`
	Version        string            `json:"version"`
	AccessLevel    string            `json:"access_level"`
	Division       *auth.DivisionDTO `json:"division"`
	Status         string            `json:"status"`
	IndexingStatus string            `json:"indexing_status"`
	IndexingError  *string           `json:"indexing_error"`
	FileName       string            `json:"file_name"`
	FileType       string            `json:"file_type"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type PaginationMeta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

type ListDocumentsFilter struct {
	Page        int
	Limit       int
	Status      string
	AccessLevel string
	DivisionID  string
}

type ListDocumentsResponse struct {
	Documents []DocumentDTO  `json:"documents"`
	Meta      PaginationMeta `json:"meta"`
}

type UploadDocumentInput struct {
	Title       string
	Version     string
	AccessLevel string
	DivisionID  string
	Status      string
	FileName    string
	ContentType string
	FileBytes   []byte
}

type UpdateDocumentInput struct {
	Title       *string `json:"title"`
	Version     *string `json:"version"`
	AccessLevel *string `json:"access_level"`
	DivisionID  *string `json:"division_id"`
	Status      *string `json:"status"`
}
