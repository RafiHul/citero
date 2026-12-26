package aiclient

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (m *MockClient) Ingest(_ context.Context, fileName string, fileType string, fileBytes []byte) ([]IngestChunk, error) {
	if len(fileBytes) == 0 {
		return nil, &IngestValidationError{Message: "File is empty or contains no readable text"}
	}

	var rawTexts []string
	var sectionTitle *string
	var pageNum *int

	switch fileType {
	case "txt", "md":
		text := strings.TrimSpace(string(fileBytes))
		if text == "" {
			return nil, &IngestValidationError{Message: "Text document contains no content"}
		}
		rawTexts = splitByMaxChars(text, 2000)
		sec := "Main Section"
		sectionTitle = &sec
	default:
		p := 1
		pageNum = &p
		rawTexts = []string{
			fmt.Sprintf("Simulated mock excerpt from document %s (%s). Upload plain text or Markdown for full content testing in mock mode.", fileName, fileType),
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
			Answer:     "I could not find any information about that in the SOP documents you are authorized to access. Please confirm directly with your division manager or PIC.",
			Citations:  []AskCitation{},
		}, nil
	}

	top := in.Chunks[0]
	quote := top.Content
	if len(quote) > 160 {
		quote = strings.TrimSpace(quote[:160]) + "..."
	}

	answer := fmt.Sprintf(
		"[Mock Copilot] Based on %s (%s), here is the relevant procedure for your question:\n\n%s",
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
