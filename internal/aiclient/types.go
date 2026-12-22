package aiclient

import (
	"context"
	"errors"
)

const EmbeddingDimensions = 1536

var ErrServiceUnavailable = errors.New("layanan AI tidak dapat dijangkau atau gagal merespons")

// IngestValidationError merepresentasikan kegagalan ekstraksi dokumen dari Mastra (HTTP 422),
// misalnya PDF hasil scan tanpa lapisan teks.
type IngestValidationError struct {
	Message string
}

func (e *IngestValidationError) Error() string {
	return e.Message
}

type IngestChunk struct {
	ChunkIndex   int       `json:"chunk_index"`
	PageNumber   *int      `json:"page_number"`
	SectionTitle *string   `json:"section_title"`
	Content      string    `json:"content"`
	Embedding    []float32 `json:"embedding"`
}

type LLMConfig struct {
	BaseURL     string  `json:"base_url"`
	APIKey      string  `json:"api_key"`
	ModelName   string  `json:"model_name"`
	Temperature float32 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
}

type ContextChunk struct {
	ChunkID       string `json:"chunk_id"`
	DocumentTitle string `json:"document_title"`
	Version       string `json:"version"`
	Location      string `json:"location"`
	Content       string `json:"content"`
}

type AskInput struct {
	LLMConfig LLMConfig      `json:"llm_config"`
	Question  string         `json:"question"`
	Chunks    []ContextChunk `json:"chunks"`
}

type AskCitation struct {
	ChunkID string `json:"chunk_id"`
	Quote   string `json:"quote"`
}

type AskOutput struct {
	IsGrounded bool          `json:"is_grounded"`
	Answer     string        `json:"answer"`
	Citations  []AskCitation `json:"citations"`
}

type Client interface {
	Ingest(ctx context.Context, fileName string, fileType string, fileBytes []byte) ([]IngestChunk, error)
	Embed(ctx context.Context, text string) ([]float32, error)
	Ask(ctx context.Context, in AskInput) (*AskOutput, error)
}
