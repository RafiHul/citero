package aiclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestHTTPClientEndpointsAndAuthHeader(t *testing.T) {
	const apiKey = "test-internal-secret"

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Internal-API-Key") != apiKey {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		switch r.URL.Path {
		case "/internal/embed":
			vec := make([]float32, EmbeddingDimensions)
			vec[0] = 1.0
			_ = json.NewEncoder(w).Encode(map[string]any{"embedding": vec})
		case "/internal/ingest":
			_ = r.ParseMultipartForm(10 << 20)
			if r.FormValue("file_type") == "pdf-scan" {
				w.WriteHeader(http.StatusUnprocessableEntity)
				_ = json.NewEncoder(w).Encode(map[string]string{"message": "PDF does not contain a readable text layer"})
				return
			}
			vec := make([]float32, EmbeddingDimensions)
			vec[0] = 0.5
			page := 1
			_ = json.NewEncoder(w).Encode(map[string]any{
				"chunks": []IngestChunk{
					{ChunkIndex: 0, PageNumber: &page, Content: "Aturan refund 50%", Embedding: vec},
				},
			})
		case "/internal/ask":
			_ = json.NewEncoder(w).Encode(AskOutput{
				IsGrounded: true,
				Answer:     "Refund 50%",
				Citations:  []AskCitation{{ChunkID: "chunk-1", Quote: "Aturan refund 50%"}},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	inMemTransport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Result(), nil
	})

	client := NewHTTPClient("http://mastra.internal", apiKey)
	client.ingestHTTP.Transport = inMemTransport
	client.standardHTTP.Transport = inMemTransport

	vec, err := client.Embed(context.Background(), "refund")
	if err != nil || len(vec) != EmbeddingDimensions {
		t.Fatalf("Embed failed: len=%d err=%v", len(vec), err)
	}

	chunks, err := client.Ingest(context.Background(), "sop.pdf", "pdf", []byte("dummy"))
	if err != nil || len(chunks) != 1 {
		t.Fatalf("Ingest failed: len=%d err=%v", len(chunks), err)
	}

	_, err = client.Ingest(context.Background(), "scan.pdf", "pdf-scan", []byte("dummy"))
	var valErr *IngestValidationError
	if !errors.As(err, &valErr) || valErr.Message != "PDF does not contain a readable text layer" {
		t.Fatalf("expected IngestValidationError, got %v", err)
	}

	ans, err := client.Ask(context.Background(), AskInput{Question: "refund?"})
	if err != nil || !ans.IsGrounded {
		t.Fatalf("Ask failed: %+v err=%v", ans, err)
	}
}

func TestMockClientCosineSimilarity(t *testing.T) {
	mock := NewMockClient()
	v1, _ := mock.Embed(context.Background(), "Bagaimana prosedur refund pembatalan pasien H-1")
	v2, _ := mock.Embed(context.Background(), "Prosedur refund untuk pembatalan pasien H-1 adalah 50 persen")
	vUnrelated, _ := mock.Embed(context.Background(), "Jadwal lembur teknisi gudang logistik malam")

	if len(v1) != EmbeddingDimensions {
		t.Fatalf("expected %d dims, got %d", EmbeddingDimensions, len(v1))
	}

	var simRelated, simUnrelated float32
	for i := 0; i < EmbeddingDimensions; i++ {
		simRelated += v1[i] * v2[i]
		simUnrelated += v1[i] * vUnrelated[i]
	}

	if simRelated <= 0.35 {
		t.Fatalf("expected related texts to exceed 0.35 cosine similarity, got %f", simRelated)
	}
	if simRelated <= simUnrelated {
		t.Fatalf("expected related similarity (%f) > unrelated similarity (%f)", simRelated, simUnrelated)
	}
}
