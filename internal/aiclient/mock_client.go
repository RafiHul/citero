package aiclient

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// MockClient menyediakan implementasi deterministik saat AI_MOCK_MODE=true
// agar seluruh alur upload dokumen, pgvector similarity, dan chat dapat diuji sebelum citero-ai dijalankan.
type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (m *MockClient) Ingest(_ context.Context, fileName string, fileType string, fileBytes []byte) ([]IngestChunk, error) {
	if len(fileBytes) == 0 {
		return nil, &IngestValidationError{Message: "File kosong atau tidak memiliki teks"}
	}

	var rawTexts []string
	var sectionTitle *string
	var pageNum *int

	switch fileType {
	case "txt", "md":
		text := strings.TrimSpace(string(fileBytes))
		if text == "" {
			return nil, &IngestValidationError{Message: "Dokumen teks tidak memiliki isi"}
		}
		rawTexts = splitByMaxChars(text, 2000)
		sec := "Bagian Utama"
		sectionTitle = &sec
	default:
		p := 1
		pageNum = &p
		rawTexts = []string{
			fmt.Sprintf("Isi simulasi (mock) dari dokumen %s (%s). Gunakan teks atau markdown untuk pengujian konten penuh di mode mock.", fileName, fileType),
		}
	}

	chunks := make([]IngestChunk, 0, len(rawTexts))
	for i, content := range rawTexts {
		vec, _ := m.Embed(context.Background(), content)
		chunks = append(chunks, IngestChunk{
			ChunkIndex:   i,
			PageNumber:   pageNum,
			SectionTitle: sectionTitle,
			Content:      content,
			Embedding:    vec,
		})
	}
	return chunks, nil
}

// Embed menghasilkan vektor 1536 dimensi ternormalisasi berbasis bag-of-words FNV hash,
// sehingga teks dengan kata kunci yang sama memiliki cosine similarity tinggi di pgvector.
func (m *MockClient) Embed(_ context.Context, text string) ([]float32, error) {
	vec := make([]float32, EmbeddingDimensions)
	tokens := tokenizeWords(text)

	if len(tokens) == 0 {
		vec[0] = 1.0
		return vec, nil
	}

	for _, tok := range tokens {
		h := fnv.New32a()
		_, _ = h.Write([]byte(tok))
		idx := int(h.Sum32() % uint32(EmbeddingDimensions))
		vec[idx] += 1.0
	}

	var normSq float64
	for _, v := range vec {
		normSq += float64(v * v)
	}
	norm := float32(math.Sqrt(normSq))
	if norm > 0 {
		for i := range vec {
			vec[i] /= norm
		}
	}

	return vec, nil
}

func (m *MockClient) Ask(_ context.Context, in AskInput) (*AskOutput, error) {
	if len(in.Chunks) == 0 {
		return &AskOutput{
			IsGrounded: false,
			Answer:     "Maaf, saya tidak menemukan informasi mengenai hal tersebut di dokumen SOP yang dapat Anda akses. Silakan konfirmasi ke Manajer atau PIC divisi terkait.",
			Citations:  []AskCitation{},
		}, nil
	}

	top := in.Chunks[0]
	quote := top.Content
	if len(quote) > 160 {
		quote = strings.TrimSpace(quote[:160]) + "..."
	}

	answer := fmt.Sprintf(
		"[Mock Copilot] Berdasarkan %s (%s), berikut informasi terkait pertanyaan Anda:\n\n%s",
		top.DocumentTitle,
		top.Version,
		quote,
	)

	return &AskOutput{
		IsGrounded: true,
		Answer:     answer,
		Citations: []AskCitation{
			{
				ChunkID: top.ChunkID,
				Quote:   quote,
			},
		},
	}, nil
}

func tokenizeWords(s string) []string {
	lower := strings.ToLower(s)
	return strings.FieldsFunc(lower, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

func splitByMaxChars(text string, maxChars int) []string {
	if len(text) <= maxChars {
		return []string{text}
	}
	var out []string
	remaining := text
	for len(remaining) > maxChars {
		out = append(out, strings.TrimSpace(remaining[:maxChars]))
		remaining = remaining[maxChars:]
	}
	if strings.TrimSpace(remaining) != "" {
		out = append(out, strings.TrimSpace(remaining))
	}
	return out
}
