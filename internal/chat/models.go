package chat

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	SenderUser      = "user"
	SenderAssistant = "assistant"
	DefaultTopK     = 8

	SafeFallbackMessage = "Maaf, saya tidak menemukan informasi mengenai hal tersebut di dokumen SOP yang dapat Anda akses. Silakan konfirmasi ke Manajer atau PIC divisi terkait."
)

// UUIDArray mengonversi slice UUID Go menjadi format literal array UUID PostgreSQL ("{uuid1,uuid2}").
type UUIDArray []uuid.UUID

func (a UUIDArray) Value() (driver.Value, error) {
	if len(a) == 0 {
		return "{}", nil
	}
	parts := make([]string, 0, len(a))
	for _, id := range a {
		parts = append(parts, id.String())
	}
	return "{" + strings.Join(parts, ",") + "}", nil
}

type ChatSession struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID uuid.UUID `gorm:"type:uuid;column:organization_id;not null"`
	UserID         uuid.UUID `gorm:"type:uuid;column:user_id;not null"`
	Title          *string   `gorm:"column:title"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (ChatSession) TableName() string {
	return "chat_sessions"
}

type ChatMessage struct {
	ID           uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SessionID    uuid.UUID       `gorm:"type:uuid;column:session_id;not null"`
	Sender       string          `gorm:"column:sender;not null"`
	Content      string          `gorm:"column:content;not null"`
	CitationsRaw json.RawMessage `gorm:"type:jsonb;column:citations;not null"`
	IsGrounded   bool            `gorm:"column:is_grounded;not null;default:true"`
	CreatedAt    time.Time       `gorm:"column:created_at"`
}

func (ChatMessage) TableName() string {
	return "chat_messages"
}

type QueryAuditLog struct {
	ID               uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID   uuid.UUID `gorm:"type:uuid;column:organization_id;not null"`
	UserID           uuid.UUID `gorm:"type:uuid;column:user_id;not null"`
	Question         string    `gorm:"column:question;not null"`
	CitedDocumentIDs UUIDArray `gorm:"type:uuid[];column:cited_document_ids;not null"`
	IsGrounded       bool      `gorm:"column:is_grounded;not null"`
	LatencyMs        int       `gorm:"column:latency_ms"`
	CreatedAt        time.Time `gorm:"column:created_at"`
}

func (QueryAuditLog) TableName() string {
	return "query_audit_logs"
}

type RetrievedChunk struct {
	ChunkID       uuid.UUID `gorm:"column:chunk_id"`
	DocumentID    uuid.UUID `gorm:"column:document_id"`
	DocumentTitle string    `gorm:"column:document_title"`
	Version       string    `gorm:"column:version"`
	PageNumber    *int      `gorm:"column:page_number"`
	SectionTitle  *string   `gorm:"column:section_title"`
	Content       string    `gorm:"column:content"`
	Similarity    float64   `gorm:"column:similarity"`
}

// Public DTOs sesuai api_contract.md

type CitationDTO struct {
	ChunkID       uuid.UUID `json:"chunk_id"`
	DocumentID    uuid.UUID `json:"document_id"`
	DocumentTitle string    `json:"document_title"`
	Version       string    `json:"version"`
	PageNumber    *int      `json:"page_number"`
	SectionTitle  *string   `json:"section_title"`
	Label         string    `json:"label"`
	Quote         string    `json:"quote"`
}

type MessageDTO struct {
	ID         uuid.UUID     `json:"id"`
	Sender     string        `json:"sender"`
	IsGrounded bool          `json:"is_grounded"`
	Content    string        `json:"content"`
	Citations  []CitationDTO `json:"citations"`
	CreatedAt  time.Time     `json:"created_at"`
}

type AskRequest struct {
	SessionID *string `json:"session_id"`
	Question  string  `json:"question"`
}

type AskResponse struct {
	SessionID uuid.UUID  `json:"session_id"`
	Message   MessageDTO `json:"message"`
}

type SessionSummaryDTO struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PaginationMeta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

type ListSessionsResponse struct {
	Sessions []SessionSummaryDTO `json:"sessions"`
	Meta     PaginationMeta      `json:"meta"`
}

type SessionHeaderDTO struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

type SessionMessagesResponse struct {
	Session  SessionHeaderDTO `json:"session"`
	Messages []MessageDTO     `json:"messages"`
}

type ChunkDetailDTO struct {
	ID            uuid.UUID `json:"id" gorm:"column:id"`
	DocumentID    uuid.UUID `json:"document_id" gorm:"column:document_id"`
	DocumentTitle string    `json:"document_title" gorm:"column:document_title"`
	Version       string    `json:"version" gorm:"column:version"`
	PageNumber    *int      `json:"page_number" gorm:"column:page_number"`
	SectionTitle  *string   `json:"section_title" gorm:"column:section_title"`
	Content       string    `json:"content" gorm:"column:content"`
}

func marshalCitations(citations []CitationDTO) (json.RawMessage, error) {
	if citations == nil {
		citations = []CitationDTO{}
	}
	b, err := json.Marshal(citations)
	if err != nil {
		return nil, fmt.Errorf("gagal encode citations: %w", err)
	}
	return json.RawMessage(b), nil
}
