package httpx

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestErrorEnvelopeFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeadersMiddleware(), CORSMiddleware([]string{"http://localhost:5173"}))
	r.GET("/restricted", func(c *gin.Context) {
		Forbidden(c, "Akses ditolak")
	})

	req := httptest.NewRequest(http.MethodGet, "/restricted", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("expected CORS origin header, got %q", got)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options: nosniff, got %q", got)
	}

	var env ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("failed to decode json: %v", err)
	}
	if env.Error.Code != CodeForbidden || env.Error.Message != "Akses ditolak" {
		t.Fatalf("unexpected error payload: %+v", env)
	}
}

func TestLimitJSONBodySizeRejectsOversizedPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(LimitJSONBodySize(256)) // 256 bytes limit
	r.POST("/echo", func(c *gin.Context) {
		var payload map[string]string
		if !BindJSON(c, &payload) {
			return
		}
		c.JSON(http.StatusOK, payload)
	})

	hugeJSON := `{"data":"` + strings.Repeat("A", 512) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/echo", bytes.NewBufferString(hugeJSON))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 Request Entity Too Large, got %d (%s)", rec.Code, rec.Body.String())
	}

	var env ErrorEnvelope
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	if env.Error.Code != CodePayloadTooLarge {
		t.Fatalf("expected PAYLOAD_TOO_LARGE, got %s", env.Error.Code)
	}
}
