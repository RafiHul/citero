package settings

import (
	"errors"
	"net/http"

	"citero-api/internal/auth"
	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc SettingsService
}

func NewHandler(svc SettingsService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetLLM(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	resp, err := h.svc.GetLLMSettings(c.Request.Context(), actor.OrgID)
	if err != nil {
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) PutLLM(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	var req UpsertLLMSettingsInput
	if !httpx.BindJSON(c, &req) {
		return
	}

	resp, err := h.svc.UpsertLLMSettings(c.Request.Context(), actor, req)
	if err != nil {
		var valErr *httpx.ValidationFault
		if errors.As(err, &valErr) {
			httpx.ValidationError(c, "Input validation failed", valErr.Fields)
			return
		}
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, resp)
}
