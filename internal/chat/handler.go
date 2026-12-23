package chat

import (
	"errors"
	"net/http"
	"strconv"

	"citero-api/internal/aiclient"
	"citero-api/internal/auth"
	"citero-api/internal/httpx"
	"citero-api/internal/settings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	svc ChatService
}

func NewHandler(svc ChatService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Ask(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	var req AskRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	resp, err := h.svc.Ask(c.Request.Context(), actor, req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Validasi input gagal", valErr.Fields)
		case errors.Is(err, settings.ErrLLMNotConfigured):
			httpx.Error(
				c,
				http.StatusUnprocessableEntity,
				httpx.CodeLLMNotConfigured,
				"Pengaturan LLM organisasi belum dikonfigurasi. Silakan hubungi Admin perusahaan Anda.",
				nil,
			)
		case errors.Is(err, settings.ErrUnsafeLLMBaseURL):
			httpx.Error(
				c,
				http.StatusUnprocessableEntity,
				httpx.CodeValidationError,
				"Base URL LLM organisasi tidak diizinkan oleh kebijakan keamanan jaringan. Silakan perbarui di Pengaturan LLM.",
				nil,
			)
		case errors.Is(err, ErrSessionNotFound):
			httpx.NotFound(c, "Sesi percakapan tidak ditemukan")
		case errors.Is(err, aiclient.ErrServiceUnavailable):
			httpx.Error(
				c,
				http.StatusBadGateway,
				httpx.CodeAIServiceUnavailable,
				"Layanan AI sedang tidak dapat merespons. Silakan coba beberapa saat lagi.",
				nil,
			)
		default:
			httpx.InternalError(c, "")
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListSessions(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		httpx.BadRequest(c, "Parameter 'page' harus berupa angka bulat positif", nil)
		return
	}
	limit, err := parsePositiveIntQuery(c, "limit", 20)
	if err != nil {
		httpx.BadRequest(c, "Parameter 'limit' harus berupa angka bulat positif", nil)
		return
	}

	resp, err := h.svc.ListSessions(c.Request.Context(), actor, page, limit)
	if err != nil {
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, resp)
}

func parsePositiveIntQuery(c *gin.Context, key string, fallback int) (int, error) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, errors.New("invalid positive int")
	}
	return v, nil
}

func (h *Handler) GetSessionMessages(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	sessionID, err := uuid.Parse(c.Param("id"))
	if err != nil || sessionID == uuid.Nil {
		httpx.BadRequest(c, "ID sesi tidak valid", nil)
		return
	}

	resp, err := h.svc.GetSessionMessages(c.Request.Context(), actor, sessionID)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			httpx.NotFound(c, "Sesi percakapan tidak ditemukan")
			return
		}
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetChunk(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	chunkID, err := uuid.Parse(c.Param("id"))
	if err != nil || chunkID == uuid.Nil {
		httpx.BadRequest(c, "ID chunk tidak valid", nil)
		return
	}

	chunk, err := h.svc.GetChunkDetail(c.Request.Context(), actor, chunkID)
	if err != nil {
		if errors.Is(err, ErrChunkNotFound) {
			httpx.NotFound(c, "Potongan dokumen tidak ditemukan")
			return
		}
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, gin.H{"chunk": chunk})
}
