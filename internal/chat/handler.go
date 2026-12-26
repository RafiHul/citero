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
		httpx.Unauthorized(c, "Authentication is required")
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
			httpx.ValidationError(c, "Input validation failed", valErr.Fields)
		case errors.Is(err, settings.ErrLLMNotConfigured):
			httpx.Error(
				c,
				http.StatusUnprocessableEntity,
				httpx.CodeLLMNotConfigured,
				"Organization LLM settings are not configured yet. Please contact your workspace Admin.",
				nil,
			)
		case errors.Is(err, settings.ErrUnsafeLLMBaseURL):
			httpx.Error(
				c,
				http.StatusUnprocessableEntity,
				httpx.CodeValidationError,
				"Organization LLM Base URL is blocked by network security policy. Please update it in LLM Settings.",
				nil,
			)
		case errors.Is(err, ErrSessionNotFound):
			httpx.NotFound(c, "Chat session not found")
		case errors.Is(err, aiclient.ErrServiceUnavailable):
			httpx.Error(
				c,
				http.StatusBadGateway,
				httpx.CodeAIServiceUnavailable,
				"AI service is temporarily unavailable. Please try again in a moment.",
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
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		httpx.BadRequest(c, "Query parameter 'page' must be a positive integer", nil)
		return
	}
	limit, err := parsePositiveIntQuery(c, "limit", 20)
	if err != nil {
		httpx.BadRequest(c, "Query parameter 'limit' must be a positive integer", nil)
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
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	sessionID, err := uuid.Parse(c.Param("id"))
	if err != nil || sessionID == uuid.Nil {
		httpx.BadRequest(c, "Invalid session ID", nil)
		return
	}

	resp, err := h.svc.GetSessionMessages(c.Request.Context(), actor, sessionID)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			httpx.NotFound(c, "Chat session not found")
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
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	chunkID, err := uuid.Parse(c.Param("id"))
	if err != nil || chunkID == uuid.Nil {
		httpx.BadRequest(c, "Invalid chunk ID", nil)
		return
	}

	chunk, err := h.svc.GetChunkDetail(c.Request.Context(), actor, chunkID)
	if err != nil {
		if errors.Is(err, ErrChunkNotFound) {
			httpx.NotFound(c, "Document chunk not found")
			return
		}
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, gin.H{"chunk": chunk})
}
