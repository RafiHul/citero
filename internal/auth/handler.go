package auth

import (
	"errors"
	"net/http"

	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc AuthService
}

func NewHandler(svc AuthService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterOrg(c *gin.Context) {
	var req RegisterOrgInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "Format JSON tidak valid", nil)
		return
	}

	resp, err := h.svc.RegisterOrg(c.Request.Context(), req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Validasi input gagal", valErr.Fields)
		case errors.Is(err, ErrSlugTaken):
			httpx.Conflict(c, "Slug organisasi sudah digunakan", map[string]string{"organization_slug": "sudah terdaftar"})
		default:
			httpx.InternalError(c, "")
		}
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "Format JSON tidak valid", nil)
		return
	}

	resp, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Validasi input gagal", valErr.Fields)
		case errors.Is(err, ErrInvalidCredentials):
			httpx.Unauthorized(c, "Slug organisasi, email, atau password salah")
		case errors.Is(err, ErrAccountInactive):
			httpx.Forbidden(c, err.Error())
		default:
			httpx.InternalError(c, "")
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Me(c *gin.Context) {
	actor, ok := GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	resp, err := h.svc.GetMe(c.Request.Context(), actor)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.NotFound(c, "Data pengguna atau organisasi tidak ditemukan")
			return
		}
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, resp)
}
