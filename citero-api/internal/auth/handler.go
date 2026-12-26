package auth

import (
	"context"
	"errors"
	"log"
	"net/http"

	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
)

type LoginGuard interface {
	Check(ctx context.Context, ip, orgSlug, email string) (locked bool, retryAfterSec int, err error)
	RecordFailure(ctx context.Context, ip, orgSlug, email string) error
	Reset(ctx context.Context, ip, orgSlug, email string) error
}

type Handler struct {
	svc        AuthService
	loginGuard LoginGuard
}

func NewHandler(svc AuthService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) WithLoginGuard(guard LoginGuard) *Handler {
	h.loginGuard = guard
	return h
}

func (h *Handler) RegisterOrg(c *gin.Context) {
	var req RegisterOrgInput
	if !httpx.BindJSON(c, &req) {
		return
	}

	resp, err := h.svc.RegisterOrg(c.Request.Context(), req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Input validation failed", valErr.Fields)
		case errors.Is(err, ErrSlugTaken):
			httpx.Conflict(c, "Organization slug is already taken", map[string]string{"organization_slug": "already registered"})
		default:
			httpx.InternalError(c, "")
		}
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginInput
	if !httpx.BindJSON(c, &req) {
		return
	}

	clientIP := c.ClientIP()
	ctx := c.Request.Context()

	if h.loginGuard != nil {
		locked, retrySec, guardErr := h.loginGuard.Check(ctx, clientIP, req.OrganizationSlug, req.Email)
		if guardErr != nil {
			log.Printf("login guard check error: %v", guardErr)
			httpx.Error(c, http.StatusServiceUnavailable, httpx.CodeInternalError, "Sign-in protection service is temporarily unavailable", nil)
			return
		}
		if locked {
			httpx.TooManyRequests(
				c,
				"Too many failed sign-in attempts. Access is temporarily locked for security.",
				retrySec,
			)
			return
		}
	}

	resp, err := h.svc.Login(ctx, req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Input validation failed", valErr.Fields)
		case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrAccountInactive):
			if h.loginGuard != nil {
				if recErr := h.loginGuard.RecordFailure(ctx, clientIP, req.OrganizationSlug, req.Email); recErr != nil {
					log.Printf("login guard record failure error: %v", recErr)
				}
			}
			httpx.Unauthorized(c, "Invalid organization slug, email, or password")
		default:
			httpx.InternalError(c, "")
		}
		return
	}

	if h.loginGuard != nil {
		if rstErr := h.loginGuard.Reset(ctx, clientIP, req.OrganizationSlug, req.Email); rstErr != nil {
			log.Printf("login guard reset error: %v", rstErr)
		}
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Me(c *gin.Context) {
	actor, ok := GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	resp, err := h.svc.GetMe(c.Request.Context(), actor)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.NotFound(c, "User or organization record not found")
			return
		}
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, resp)
}
