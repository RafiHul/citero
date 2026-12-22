package organization

import (
	"errors"
	"net/http"
	"strconv"

	"citero-api/internal/auth"
	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	svc OrganizationService
}

func NewHandler(svc OrganizationService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListDivisions(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	divs, err := h.svc.ListDivisions(c.Request.Context(), actor.OrgID)
	if err != nil {
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, gin.H{"divisions": divs})
}

func (h *Handler) CreateDivision(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	var req CreateDivisionInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "Format JSON tidak valid", nil)
		return
	}

	div, err := h.svc.CreateDivision(c.Request.Context(), actor.OrgID, req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Validasi input gagal", valErr.Fields)
		case errors.Is(err, ErrDivisionExists):
			httpx.Conflict(c, err.Error(), map[string]string{"name": "sudah ada"})
		default:
			httpx.InternalError(c, "")
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"division": div})
}

func (h *Handler) ListUsers(c *gin.Context) {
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

	resp, err := h.svc.ListUsers(c.Request.Context(), actor.OrgID, page, limit)
	if err != nil {
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) CreateUser(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	var req CreateUserInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "Format JSON tidak valid", nil)
		return
	}

	user, err := h.svc.CreateUser(c.Request.Context(), actor.OrgID, req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Validasi input gagal", valErr.Fields)
		case errors.Is(err, ErrEmailExists):
			httpx.Conflict(c, err.Error(), map[string]string{"email": "sudah terdaftar"})
		default:
			httpx.InternalError(c, "")
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) UpdateUser(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil || targetID == uuid.Nil {
		httpx.BadRequest(c, "ID pengguna tidak valid", nil)
		return
	}

	var req UpdateUserInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "Format JSON tidak valid", nil)
		return
	}

	user, err := h.svc.UpdateUser(c.Request.Context(), actor, targetID, req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Validasi input gagal", valErr.Fields)
		case errors.Is(err, ErrUserNotFound):
			httpx.NotFound(c, "Pengguna tidak ditemukan")
		default:
			httpx.InternalError(c, "")
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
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
