package aiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

type HTTPClient struct {
	baseURL        string
	internalAPIKey string
	ingestHTTP     *http.Client
	standardHTTP   *http.Client
}

func NewHTTPClient(baseURL, internalAPIKey string) *HTTPClient {
	return &HTTPClient{
		baseURL:        strings.TrimRight(baseURL, "/"),
		internalAPIKey: internalAPIKey,
		ingestHTTP:     &http.Client{Timeout: 3 * time.Minute},
		standardHTTP:   &http.Client{Timeout: 45 * time.Second},
	}
}

func (c *HTTPClient) Ingest(ctx context.Context, fileName string, fileType string, fileBytes []byte) ([]IngestChunk, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(fileBytes); err != nil {
		return nil, err
	}
	if err := writer.WriteField("file_type", fileType); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/ingest", &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-Internal-API-Key", c.internalAPIKey)

	resp, err := c.ingestHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to read ingest response", ErrServiceUnavailable)
	}

	if resp.StatusCode == http.StatusUnprocessableEntity {
		return nil, &IngestValidationError{Message: extractErrorMessage(respBytes, "Document text could not be extracted")}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrServiceUnavailable, resp.StatusCode)
	}

	var parsed struct {
		Chunks []IngestChunk `json:"chunks"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("%w: invalid JSON response", ErrServiceUnavailable)
	}
	if len(parsed.Chunks) == 0 {
		return nil, &IngestValidationError{Message: "Document did not produce any indexable text chunks"}
	}
	for _, ch := range parsed.Chunks {
		if len(ch.Embedding) != EmbeddingDimensions {
			return nil, fmt.Errorf("%w: embedding dimension %d does not match expected %d", ErrServiceUnavailable, len(ch.Embedding), EmbeddingDimensions)
		}
	}

	return parsed.Chunks, nil
}

func (c *HTTPClient) Embed(ctx context.Context, text string) ([]float32, error) {
	payload, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/embed", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-API-Key", c.internalAPIKey)

	resp, err := c.standardHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrServiceUnavailable, resp.StatusCode)
	}

	var parsed struct {
		Embedding []float32 `json:"embedding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("%w: failed to decode embedding response", ErrServiceUnavailable)
	}
	if len(parsed.Embedding) != EmbeddingDimensions {
		return nil, fmt.Errorf("%w: embedding dimension %d does not match expected %d", ErrServiceUnavailable, len(parsed.Embedding), EmbeddingDimensions)
	}

	return parsed.Embedding, nil
}

func (c *HTTPClient) Ask(ctx context.Context, in AskInput) (*AskOutput, error) {
	payload, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/ask", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-API-Key", c.internalAPIKey)

	resp, err := c.standardHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrServiceUnavailable, resp.StatusCode)
	}

	var out AskOutput
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("%w: failed to decode ask response", ErrServiceUnavailable)
	}

	return &out, nil
}

func extractErrorMessage(raw []byte, fallback string) string {
	var env struct {
		Message string `json:"message"`
		Error   any    `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err == nil {
		if strings.TrimSpace(env.Message) != "" {
			return strings.TrimSpace(env.Message)
		}
		switch v := env.Error.(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		case map[string]any:
			if msg, ok := v["message"].(string); ok && strings.TrimSpace(msg) != "" {
				return strings.TrimSpace(msg)
			}
		}
	}
	return fallback
}
